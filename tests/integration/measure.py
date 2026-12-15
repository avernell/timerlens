"""Per-invocation GNU time measurements on Linux."""
import os
import signal
import statistics
import subprocess
import tempfile
import time

MODES = ('full', 'no-journal')

def measured(args, timeout=10):
    # GNU time forks after its own small executable has been loaded, avoiding
    # the Python parent's pre-exec RSS being charged to the measured command.
    env = {**os.environ, 'LC_ALL':'C', 'SYSTEMD_COLORS':'0', 'SYSTEMD_PAGER':'cat'}
    tool = '/usr/bin/time'
    if not os.access(tool, os.X_OK):
        raise RuntimeError('GNU time required at /usr/bin/time')
    with tempfile.TemporaryDirectory() as tmp, tempfile.TemporaryFile() as out, tempfile.TemporaryFile() as err:
        metrics_path = os.path.join(tmp, 'metrics')
        cmd = [tool, '-q', '-o', metrics_path, '-f', '%M %U %S', '--', *map(str,args)]
        start = time.monotonic_ns()
        p = subprocess.Popen(cmd, stdout=out, stderr=err, env=env, start_new_session=True)
        try:
            p.wait(timeout=timeout)
        except BaseException:
            try: os.killpg(p.pid, signal.SIGKILL)
            except ProcessLookupError: pass
            p.wait()
            raise
        wall_ms = (time.monotonic_ns()-start)/1e6
        with open(metrics_path, encoding='ascii') as f:
            rss, user, system = f.read().split()
        out.seek(0); err.seek(0)
        result = subprocess.CompletedProcess(args, p.returncode,
            out.read(2**21).decode('utf-8', errors='strict'),
            err.read(2**16).decode('utf-8', errors='replace'))
        metrics = {'wall_ms': round(wall_ms, 3), 'max_rss_kib': int(rss),
                   'cpu_ms': round((float(user)+float(system))*1000,3)}
        return result, metrics

def stats(values):
    if not values: return None
    return {'n': len(values), 'min': min(values), 'median': round(statistics.median(values),3),
            'max': max(values)}

def summarize(samples):
    return {mode: {'attempted': sum(s['mode']==mode for s in samples),
                  'passed': len(valid),
                  **{field:stats([s[field] for s in valid]) for field in ('wall_ms','max_rss_kib','cpu_ms')}}
            for mode in MODES
            for valid in [[s for s in samples if s['mode']==mode and s['status']=='pass']]}
