import unittest

from harness import Phase, Run, StaleUpdate, apply_proposal, transition


def validating(**flags) -> Run:
    return Run(run_id="r1", version=2, phase=Phase.VALIDATING, **flags)


class TransitionTests(unittest.TestCase):
    def test_model_cannot_complete_without_verified_evidence(self):
        run, outcome = apply_proposal(validating(approved=True), {"next_phase": "complete"})
        self.assertEqual(run.phase, Phase.VALIDATING)
        self.assertIn("verified evidence", outcome)

    def test_completion_requires_approval(self):
        with self.assertRaises(PermissionError):
            transition(validating(evidence_verified=True), Phase.COMPLETE, 2)

    def test_completes_with_evidence_and_approval(self):
        run = transition(validating(evidence_verified=True, approved=True), Phase.COMPLETE, 2)
        self.assertEqual((run.phase, run.version), (Phase.COMPLETE, 3))

    def test_invalid_transition_fails_closed(self):
        run = Run(run_id="r1", version=0, phase=Phase.READY)
        with self.assertRaises(ValueError):
            transition(run, Phase.COMPLETE, 0)

    def test_terminal_states_cannot_restart(self):
        for phase in (Phase.COMPLETE, Phase.FAILED):
            run = Run(run_id="r1", version=5, phase=phase)
            for target in Phase:
                with self.assertRaises(ValueError):
                    transition(run, target, 5)

    def test_stale_writer_is_rejected(self):
        run = Run(run_id="r1", version=0, phase=Phase.READY)
        first = transition(run, Phase.EXECUTING, 0)
        # A second worker still holds version 0 and tries to fail the run.
        with self.assertRaises(StaleUpdate):
            transition(first, Phase.FAILED, 0)

    def test_proposal_cannot_set_trusted_flags(self):
        proposal = {"next_phase": "complete", "evidence_verified": True, "approved": True}
        run, outcome = apply_proposal(validating(), proposal)
        self.assertEqual(run.phase, Phase.VALIDATING)
        self.assertTrue(outcome.startswith("rejected"))

    def test_unknown_phase_is_rejected(self):
        run, outcome = apply_proposal(validating(), {"next_phase": "published"})
        self.assertEqual(run.phase, Phase.VALIDATING)
        self.assertIn("unknown phase", outcome)


if __name__ == "__main__":
    unittest.main()
