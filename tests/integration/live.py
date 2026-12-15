#!/usr/bin/env python3
"""Isolated, opt-in systemd user-manager integration campaign (standard library only)."""
import argparse
import hashlib
import platform
from measure import measured, summarize, MODES
import json
import os
from pathlib import Path
import secrets
import shutil
import signal
import subprocess
import sys
import time

ERROR_CODES = {'TL003','TL004','TL005','TL011','TL013','TL015','TL016'}

def run(args, timeout=12):
    p = subprocess.run([str(x) for x in args], capture_output=True, text=True,
                       timeout=timeout, env={**os.environ, 'LC_ALL':'C', 'SYSTEMD_COLORS':'0', 'SYSTEMD_PAGER':'cat'})
    return p

def ctl(*args):
    return run(['systemctl','--user','--no-pager','--no-ask-password',*args])

def check(p):
    if p.returncode:
        raise RuntimeError(f'command failed ({p.returncode}): {p.stderr.strip()[:600]}')
    return p.stdout

def props(unit):
    raw = ctl('show','--all','--property=LoadState,ActiveState,SubState,Result,ExecMainStatus,ConditionResult,LastTriggerUSec,UnitFileState,NeedDaemonReload,ConditionTimestamp,InvocationID,ExecMainCode,ExecMainExitTimestamp','--',unit)
    return dict(line.split('=',1) for line in raw.stdout.splitlines() if '=' in line)

def fixtures(prefix, true, false, sleep):
    base = '[Unit]\nDescription=TimerLens disposable integration fixture\n'
    service = lambda exe, extra='': base+'[Service]\nType=oneshot\n'+f'ExecStart={exe}\n'+extra
    timer = lambda name, sec='1h': base+'[Timer]\n'+f'Unit={prefix}-{name}.service\nOnActiveSec={sec}\nAccuracySec=1ms\n'
    return {
      'waiting': (timer('waiting'), service(true)),
      'inactive': (timer('inactive'), service(true)),
      'exit': (timer('exit','1s'), service(false)),
      'exec': (timer('exec'), service(f'/__{prefix}_nonexistent__/executable')),
      'remain': (timer('remain'), service(true,'RemainAfterExit=yes\n')),
      'timeout': (timer('timeout'), service(sleep+' 5','TimeoutStartSec=1s\nTimeoutStopSec=1s\n')),
      'condition': (timer('condition'), service(true).replace('[Service]',f'ConditionPathExists=/__{prefix}_nonexistent__\n[Service]')),
      'missing-target': (timer('missing-target'), None),
      'disabled': (timer('disabled')+'[Install]\nWantedBy=timers.target\n', service(true)),
      'reload': (timer('reload'), service(true)),
      'start-limit': (timer('start-limit'), service(true, 'Restart=always\nRestartSec=200ms\n').replace('Type=oneshot', 'Type=exec').replace('[Service]', 'StartLimitIntervalSec=60s\nStartLimitBurst=1\n[Service]')),
      'completed': (timer('completed','1s'), service(true)),
    }

CASES = {
    'waiting': (set(), ERROR_CODES|{'TL002','TL007','TL014'}),
    'inactive': ({'TL002'}, ERROR_CODES|{'TL007'}),
    'exit': ({'TL004'}, {'TL005','TL011','TL013','TL015','TL016'}),
    'exec': ({'TL004','TL005'}, {'TL011','TL013'}),
    'remain': ({'TL006','TL007'}, ERROR_CODES),
    'timeout': ({'TL004','TL011'}, {'TL005','TL013'}),
    'condition': ({'TL010'}, ERROR_CODES),
    'missing-target': ({'TL003'}, {'TL004','TL005','TL011','TL013','TL015'}),
    'missing-timer': ({'TL015'}, {'TL003','TL004','TL005'}),
    'disabled': ({'TL001','TL002'}, ERROR_CODES|{'TL014'}),
    'start-limit': ({'TL004','TL013'}, {'TL005','TL011','TL015','TL016'}),
    'completed': (set(), ERROR_CODES|{'TL002','TL007','TL010','TL014'}),
    'reload': ({'TL012'}, ERROR_CODES|{'TL014'}),
}

def evaluate_report(report, required, forbidden):
    codes = {f['code'] for f in report['findings']}
    return sorted(codes), sorted(required-codes), sorted(forbidden&codes)

def validate(report, case, timer, required, forbidden, mode):
    snap=report['snapshot']
    if report['schema_version']!=1 or snap['scope']!='user' or snap['timer']!=timer:
        raise RuntimeError('Wrong report identity or schema')
    codes,missing,unexpected=evaluate_report(report,required,forbidden)
    # All cases have a deliberately bounded set of allowed codes, not merely
    # a subset of known false positives. Missing target can also be inactive.
    allowed=required|({'TL002'} if case=='missing-target' else set())
    unexpected=sorted(set(unexpected)|(set(codes)-allowed))
    for key in ('journal','manager_journal'):
        if mode=='no-journal':
            if key in snap: raise RuntimeError('Journal present in no-journal mode')
            continue
        sample=snap[key]
        if sample['messages_included'] or any('message' in e for e in sample.get('entries',[])):
            raise RuntimeError('Unexpected raw journal messages')
        if len(sample.get('entries',[]))>40: raise RuntimeError('Journal limit exceeded')
    return codes,missing,unexpected

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--binary', type=Path, default=Path('./timerlens'))
    parser.add_argument('--out', type=Path, default=Path('lab010-results.json'))
    parser.add_argument('--apply', action='store_true', help='create and remove temporary user units, reload user manager')
    parser.add_argument('--repeats', type=int, default=5, help='measured repetitions per case per mode (1–20)')
    a = parser.parse_args()
    if not 1 <= a.repeats <= 20: parser.error('--repeats must be between 1 and 20')
    if not a.apply:
        for name,(req,forbid) in CASES.items(): print(name, 'required:', sorted(req), 'forbidden:', sorted(forbid))
        print(f'{len(CASES)*a.repeats*len(MODES)} measured invocations planned, plus {len(CASES)} baseline checks.')
        print('Dry run only; no systemd commands executed.')
        return 0
    if not os.access('/usr/bin/time',os.X_OK): raise SystemExit('Install GNU time before running the campaign (/usr/bin/time).')
    if os.geteuid()==0: raise SystemExit('Run as your normal desktop user, never root.')
    binary = a.binary.resolve(strict=True)
    if not binary.is_file() or not os.access(binary,os.X_OK): raise SystemExit('Binary is not executable')
    runtime = Path(os.environ['XDG_RUNTIME_DIR']).resolve(strict=True)
    if runtime.stat().st_uid != os.getuid(): raise SystemExit('Runtime directory not owned by current user')
    unitdir = runtime/'systemd'/'user'
    check(ctl('show','--property=Version'))
    tools = [shutil.which(x) for x in ('true','false','sleep')]
    if not all(tools): raise SystemExit('Missing standard true/false/sleep executables')
    prefix = 'timerlens-lab010-'+secrets.token_hex(8)
    cases = fixtures(prefix,*tools)
    report = {'schema':3,'prefix':prefix,'version':check(run([binary,'--version'])).strip(),
              'systemd_version':check(ctl('--version')).splitlines()[0], 'cases':[], 'cleanup_errors':[], 'benchmark':{
                  'repeats_per_mode':a.repeats, 'modes':list(MODES),
                  'binary_sha256':hashlib.sha256(binary.read_bytes()).hexdigest(),
                  'kernel':platform.release(), 'architecture':platform.machine(),
                  'logical_cpus':os.cpu_count(), 'python':platform.python_version(),
                  'measurement':'GNU time %M via a small launcher; wall includes launcher startup and Python wait overhead; RSS is the kernel-reported maximum, not aggregate process-tree RAM; CPU is rounded to centiseconds by GNU time',
                  'cache_policy':'warm repeated invocations; no cache flushing; alternating mode order'}}
    created=[]; units=[]; reloaded=False
    def name(case,suffix): return f'{prefix}-{case}.{suffix}'
    def save():
        report['benchmark']['summary']=summarize([x for r in report['cases'] for x in r.get('samples',[])])
        a.out.write_text(json.dumps(report,indent=2)+'\n')
    def interrupt(signum,frame): raise KeyboardInterrupt(f'signal {signum}')
    signal.signal(signal.SIGTERM,interrupt)
    try:
        unitdir.mkdir(parents=True,exist_ok=True)
        if unitdir.resolve()!=unitdir or unitdir.stat().st_uid!=os.getuid(): raise RuntimeError('Unsafe runtime unit directory')
        for case,(timer,service) in cases.items():
            for suffix,content in [('timer',timer),('service',service)]:
                u=name(case,suffix)
                if props(u).get('LoadState')!='not-found': raise RuntimeError(f'Cannot establish unused unit name: {u}')
                if content is None: continue
                path=unitdir/u
                with path.open('x') as f:
                    created.append(path); units.append(u); f.write(content)
        reloaded=True
        check(ctl('daemon-reload'))
        for case,(required,forbidden) in CASES.items():
            row={'case':case,'status':'error'}
            report['cases'].append(row)
            timer=name(case,'timer'); service=name(case,'service')
            try:
                if case in {'waiting','exit','exec','remain','timeout','condition','start-limit','completed','reload'}:
                    check(ctl('start','--',timer))
                if case in {'exec','remain','timeout','condition'}:
                    p=ctl('start','--',service)
                    row['service_start_rc']=p.returncode
                    if case in {'remain','condition'}: check(p)
                if case=='start-limit':
                    # A clean exit avoids retaining a previous exit-code result on older systemd.
                    # Restart=always then exercises the actual rate-limit transition.
                    row['service_start_rc']=ctl('start','--',service).returncode
                    deadline=time.monotonic()+12
                    while time.monotonic()<deadline:
                        p=props(service)
                        if p.get('ActiveState')=='failed' and p.get('Result')=='start-limit-hit': break
                        time.sleep(.15)
                    else:
                        row['service_observed']=props(service)
                        raise RuntimeError('Automatic restart did not establish start-limit-hit')
                if case=='completed':
                    deadline=time.monotonic()+12
                    while time.monotonic()<deadline:
                        t,p=props(timer),props(service)
                        if t.get('LastTriggerUSec') not in ('',None,'n/a') and p.get('ConditionTimestamp') not in ('',None,'n/a') and p.get('ActiveState')=='inactive': break
                        time.sleep(.15)
                    else: raise RuntimeError('Successful timer execution not observed')
                if case=='reload':
                    # Modify only our own disposable timer after the last reload.
                    time.sleep(.05)
                    with (unitdir/timer).open('a') as f: f.write('\n# LAB-009 change after daemon-reload\n')
                if case=='exit':
                    deadline=time.monotonic()+12
                    while time.monotonic()<deadline and props(service).get('ActiveState')!='failed': time.sleep(.15)
                    if props(service).get('ActiveState')!='failed': raise RuntimeError('Timer did not produce expected failure within 12 s')
                row['timer_observed']=props(timer); row['service_observed']=props(service)
                # Verify fixture truth independently before checking TimerLens.
                t,p=row['timer_observed'],row['service_observed']
                expected={'waiting':(t,'ActiveState','active'),'inactive':(t,'ActiveState','inactive'),
                          'exit':(p,'Result','exit-code'),'exec':(p,'ExecMainStatus','203'),
                          'remain':(p,'ActiveState','active'),'timeout':(p,'Result','timeout'),
                          'condition':(p,'ConditionResult','no'),'missing-target':(p,'LoadState','not-found'),
                          'missing-timer':(t,'LoadState','not-found'),
                          'disabled':(t,'UnitFileState','disabled'),'reload':(t,'NeedDaemonReload','yes'),
                          'start-limit':(p,'Result','start-limit-hit'),'completed':(p,'Result','success')}[case]
                if expected[0].get(expected[1])!=expected[2]: raise RuntimeError('Fixture ground truth not established: '+str(expected[1:]))
                if case=='completed' and (p.get('ExecMainCode')!='1' or p.get('ExecMainStatus')!='0' or p.get('ExecMainExitTimestamp') in ('',None,'n/a')):
                    raise RuntimeError('Successful process exit not independently established')
                start=time.monotonic()
                result=run([binary,'explain',timer,'--user','--json'],timeout=10)
                row['wall_ms']=round((time.monotonic()-start)*1000,2)
                row['returncode']=result.returncode
                parsed=json.loads(check(result)); row['report']=parsed
                codes,missing,unexpected=validate(parsed,case,timer,required,forbidden,'full')
                row.update(codes=codes,missing=missing,unexpected=unexpected,status='fail' if missing or unexpected else 'pass')
                if row['status']=='pass':
                    row['samples']=[]
                    for rep in range(a.repeats):
                        for mode in (MODES if rep%2==0 else tuple(reversed(MODES))):
                            sample={'mode':mode,'repeat':rep+1,'status':'error'}
                            row['samples'].append(sample)
                            try:
                                args=[binary,'explain',timer,'--user','--json']
                                if mode=='no-journal': args.append('--no-journal')
                                result,metrics=measured(args)
                                sample.update(metrics,returncode=result.returncode)
                                doc=json.loads(check(result))
                                c,m,u=validate(doc,case,timer,required,forbidden,mode)
                                sample.update(codes=c,missing=m,unexpected=u)
                                sample['journal_statuses']={k:doc['snapshot'][k]['status'] for k in ('journal','manager_journal') if k in doc['snapshot']}
                                sample['status']='fail' if m or u or c!=codes else 'pass'
                                if c!=codes: sample['error']='Diagnostic codes changed from baseline'
                            except Exception as e: sample['error']=str(e)
                    row['benchmark_summary']=summarize(row['samples'])
                    if any(s['status']!='pass' for s in row['samples']): row['status']='fail'
            except Exception as e: row['error']=str(e)
            print(f"{case:16} {row['status']:5} {','.join(row.get('codes',[]))} {row.get('error','')}",flush=True)
            save()
    except (Exception,KeyboardInterrupt) as e:
        report['campaign_error']=str(e)
        print(f'Campaign interrupted: {e}',file=sys.stderr)
    finally:
        # Stop only units whose files this process actually created.
        for suffix in ('.timer','.service'):
            for u in units:
                if u.endswith(suffix) and reloaded:
                    try: check(ctl('stop','--',u))
                    except Exception as e: report['cleanup_errors'].append(f'{u}: {e}')
                    # reset-failed may return nonzero when unit is already unloaded.
                    try: ctl('reset-failed','--',u)
                    except Exception as e: report['cleanup_errors'].append(f'{u}: {e}')
        for path in created:
            try: path.unlink()
            except OSError as e: report['cleanup_errors'].append(str(e))
        if reloaded:
            try: check(ctl('daemon-reload'))
            except Exception as e: report['cleanup_errors'].append(str(e))
        save()
    ok = len(report['cases'])==len(CASES) and all(r['status']=='pass' for r in report['cases']) and not report['cleanup_errors'] and 'campaign_error' not in report
    print(f"{sum(r['status']=='pass' for r in report['cases'])}/{len(CASES)} passed; cleanup errors: {len(report['cleanup_errors'])}; report: {a.out}")
    return 0 if ok else 1

if __name__=='__main__': sys.exit(main())
