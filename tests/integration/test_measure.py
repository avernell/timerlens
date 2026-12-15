import subprocess
import os
import sys
import unittest
from measure import measured, stats, summarize
from live import validate, CASES

class TestMeasure(unittest.TestCase):
    def test_success(self):
        p,m=measured([sys.executable,'-c','print("ok")'])
        self.assertEqual((p.returncode,p.stdout.strip()),(0,'ok'))
        self.assertGreater(m['max_rss_kib'],0)
        self.assertGreater(m['wall_ms'],0)
    def test_parent_rss_not_inherited(self):
        payload = bytearray(64 * 1024 * 1024)
        p,m = measured(['/bin/true'])
        self.assertEqual(p.returncode,0)
        self.assertLess(m['max_rss_kib'],len(payload)//1024)
    def test_allocating_child(self):
        p,m = measured([sys.executable,'-c','x=bytearray(48*1024*1024); print(len(x))'])
        self.assertEqual(p.returncode,0)
        self.assertGreaterEqual(m['max_rss_kib'], 40*1024)
    def test_exit(self):
        p,_=measured([sys.executable,'-c','raise SystemExit(7)'])
        self.assertEqual(p.returncode,7)
    def test_timeout(self):
        with self.assertRaises(subprocess.TimeoutExpired):
            measured([sys.executable,'-c','import time; time.sleep(10)'],timeout=.03)
    def test_stats(self):
        self.assertEqual(stats([1,9,2,4]),{'n':4,'min':1,'median':3.0,'max':9})
        self.assertIsNone(stats([]))
    def test_invalid_excluded(self):
        s=summarize([{'mode':'full','status':'pass','wall_ms':2,'max_rss_kib':3,'cpu_ms':1},
                     {'mode':'full','status':'fail','wall_ms':999}])
        self.assertEqual(s['full']['attempted'],2)
        self.assertEqual(s['full']['wall_ms']['max'],2)
        self.assertIsNone(s['no-journal']['wall_ms'])
    def test_exact_allowed_and_mode(self):
        req,forbid=CASES['waiting']
        snap={'scope':'user','timer':'x.timer'}
        report={'schema_version':1,'snapshot':snap,'findings':[{'code':'TL006'}]}
        self.assertEqual(validate(report,'waiting','x.timer',req,forbid,'no-journal')[2],['TL006'])
        snap['journal']={}
        with self.assertRaises(RuntimeError): validate(report,'waiting','x.timer',req,forbid,'no-journal')
    def test_full_privacy(self):
        req,forbid=CASES['waiting']
        j={'messages_included':False}
        snap={'scope':'user','timer':'x.timer','journal':j,'manager_journal':j}
        report={'schema_version':1,'snapshot':snap,'findings':[]}
        self.assertEqual(validate(report,'waiting','x.timer',req,forbid,'full'),([],[],[]))
        j['entries']=[{'message':'private'}]
        with self.assertRaises(RuntimeError): validate(report,'waiting','x.timer',req,forbid,'full')
if __name__=='__main__': unittest.main()
