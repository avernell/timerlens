import unittest
from live import fixtures, CASES, evaluate_report

class TestCampaign(unittest.TestCase):
    def test_matrix(self):
        f=fixtures('timerlens-lab007-example','/usr/bin/true','/usr/bin/false','/usr/bin/sleep')
        self.assertEqual(set(f)|{'missing-timer'},set(CASES))
        for name,(timer,service) in f.items():
            self.assertIn('Unit=timerlens-lab007-example-'+name+'.service',timer)
            if name == 'disabled':
                self.assertIn('[Install]\nWantedBy=timers.target\n',timer)
            else:
                self.assertNotIn('[Install]',timer)
        self.assertIsNone(f['missing-target'][1])
        self.assertIn('OnActiveSec=1s\n',f['exit'][0])
        self.assertIn('OnActiveSec=1s\n',f['completed'][0])
        self.assertIn('StartLimitBurst=1\n[Service]',f['start-limit'][1])
    def test_expected(self):
        for name,(required,forbidden) in CASES.items():
            with self.subTest(name=name):
                self.assertFalse(required&forbidden)
                report={'findings':[{'code':c} for c in required]}
                self.assertEqual(evaluate_report(report,required,forbidden)[1:],([],[]))
    def test_detect_missing_unexpected(self):
        self.assertEqual(evaluate_report({'findings':[{'code':'TL005'}]}, {'TL004'}, {'TL005'}),(['TL005'],['TL004'],['TL005']))
if __name__=='__main__': unittest.main()
