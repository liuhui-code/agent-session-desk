import unittest
from probe_native_threads import parse_thread_count, parse_tcp_fds


class ThreadTableTests(unittest.TestCase):
    def test_fixed_darwin_thread_table_counts_only_owned_rows(self):
        raw = 'USER     PID   TT   %CPU STAT COMMAND\nfixture  123   ??    0.0 S    psmux\n         123         0.0 S\n'
        self.assertEqual(parse_thread_count(raw, 123), 2)

    def test_missing_header_empty_truncated_or_other_pid_is_not_zero(self):
        for raw in ('', 'USER NAME\nfixture psmux', 'USER PID\n',
                    'USER PID\nfixture\n', 'USER PID\nfixture 124\n'):
            with self.subTest(raw=raw), self.assertRaises(RuntimeError):
                parse_thread_count(raw, 123)

    def test_owned_tcp_fd_fields_count_handles_without_collecting_endpoints(self):
        self.assertEqual(parse_tcp_fds('p123\nf4\ntIPv4\nf5\ntIPv4\n', 123), 2)
        for raw in ('', 'p124\nf4\n', 'p123\nf4\nf4\n', 'p123\nnprivate-endpoint\n'):
            with self.subTest(raw=raw), self.assertRaises(RuntimeError):
                parse_tcp_fds(raw, 123)


if __name__ == '__main__':
    unittest.main()
