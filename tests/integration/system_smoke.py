#!/usr/bin/env python3
"""Read-only smoke test of the system manager; does not install/start units."""
import argparse
import json
from pathlib import Path
import secrets
import subprocess
import os

def main():
    ap=argparse.ArgumentParser(description=__doc__)
    ap.add_argument('--binary',type=Path,default=Path('./timerlens'))
    ap.add_argument('--out',type=Path,default=Path('system-results.json'))
    a=ap.parse_args()
    binary=a.binary.resolve(strict=True)
    env={**os.environ,'LC_ALL':'C','SYSTEMD_COLORS':'0','SYSTEMD_PAGER':'cat'}
    def run(args):
        return subprocess.run(args,check=True,capture_output=True,text=True,timeout=15,env=env).stdout
    def inspect(unit):
        r=json.loads(run([str(binary),'explain',unit,'--json','--no-journal']))
        assert r['schema_version']==1 and r['snapshot']['scope']=='system' and r['snapshot']['timer']==unit
        assert 'journal' not in r['snapshot'] and 'manager_journal' not in r['snapshot']
        return r
    absent='timerlens-smoke-'+secrets.token_hex(12)+'.timer'
    r=inspect(absent)
    assert r['snapshot']['timer_properties']['LoadState']=='not-found'
    assert [f['code'] for f in r['findings']]==['TL015']
    units=run(['systemctl','--system','list-units','--type=timer','--state=active','--no-legend','--plain','--no-pager']).splitlines()
    if not units: raise RuntimeError('No active system timer available to exercise loaded-unit collection')
    unit=units[0].split()[0]
    loaded=inspect(unit)
    assert loaded['snapshot']['timer_properties']['LoadState']=='loaded'
    a.out.write_text(json.dumps({'status':'pass','missing_timer':r,'loaded_timer':loaded},indent=2)+'\n')
    print('System manager: missing and loaded timer read-only checks passed')
if __name__=='__main__': main()
