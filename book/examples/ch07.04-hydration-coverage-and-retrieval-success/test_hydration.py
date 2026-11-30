"""Failure-injection tests: check both the metric and the decision."""

import unittest

from hydration import Slot, call_success_rate, capability_note, coverage, decide, refund_example


def plan(policy="satisfied", history="satisfied"):
    return [
        Slot("identity.customer", True, "satisfied"),
        Slot("order.current_state", True, "satisfied"),
        Slot("policy.refund_rule", True, policy),
        Slot("support.related_cases", False, history, empty_ok=True),
    ]


class HydrationCoverageTest(unittest.TestCase):
    def test_refund_example_calls_succeed_but_context_is_not_ready(self):
        slots = refund_example()
        self.assertEqual(call_success_rate(slots), (4, 4))
        self.assertEqual(coverage(slots, required=True), (2, 3))
        self.assertEqual(coverage(slots, required=False), (1, 1))
        self.assertEqual(decide(slots), "stop")

    def test_denied_optional_source_degrades_and_tells_model(self):
        slots = plan(history="denied")
        self.assertEqual(coverage(slots, required=False), (0, 1))
        self.assertEqual(decide(slots), "degrade")
        self.assertEqual(
            capability_note(slots),
            ["support.related_cases unavailable; do not make claims based on it."],
        )

    def test_required_policy_timeout_stops(self):
        self.assertEqual(decide(plan(policy="timeout")), "stop")

    def test_empty_history_can_satisfy_its_slot(self):
        slots = plan(history="empty")
        self.assertEqual(coverage(slots, required=False), (1, 1))
        self.assertEqual(decide(slots), "proceed")

    def test_empty_policy_does_not_satisfy_its_slot(self):
        self.assertEqual(decide(plan(policy="empty")), "stop")

    def test_stale_and_excluded_results_stay_unhydrated(self):
        for outcome in ("stale", "excluded"):
            with self.subTest(outcome=outcome):
                self.assertEqual(decide(plan(policy=outcome)), "stop")

    def test_unknown_outcome_is_rejected(self):
        with self.assertRaises(ValueError):
            Slot("policy.refund_rule", True, "ok")


if __name__ == "__main__":
    unittest.main()
