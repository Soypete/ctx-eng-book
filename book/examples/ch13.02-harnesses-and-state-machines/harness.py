"""A minimal harness reducer: the model proposes transitions, software commits them.

The run is a research workflow (search, fetch, extract, synthesize). The model's
output is treated as a proposal; transition() is the only code that changes state.
All data is invented. State is in memory; persistence is out of scope.
"""

from dataclasses import dataclass, replace
from enum import Enum


class Phase(str, Enum):
    READY = "ready"
    EXECUTING = "executing"
    VALIDATING = "validating"
    COMPLETE = "complete"
    FAILED = "failed"


# Allowed transitions. Terminal phases have no exits, so they cannot restart silently.
ALLOWED = {
    Phase.READY: {Phase.EXECUTING, Phase.FAILED},
    Phase.EXECUTING: {Phase.VALIDATING, Phase.FAILED},
    Phase.VALIDATING: {Phase.COMPLETE, Phase.EXECUTING, Phase.FAILED},
    Phase.COMPLETE: set(),
    Phase.FAILED: set(),
}


@dataclass(frozen=True)
class Run:
    run_id: str
    version: int
    phase: Phase
    evidence_verified: bool = False
    approved: bool = False


class StaleUpdate(RuntimeError):
    """Another writer committed first; reload and decide again."""


def transition(run: Run, target: Phase, expected_version: int) -> Run:
    # Another writer committed first: reload and decide again.
    if run.version != expected_version:
        raise StaleUpdate("stale workflow update")
    # Terminal states map to an empty set, so they cannot restart.
    if target not in ALLOWED[run.phase]:
        raise ValueError(f"invalid transition: {run.phase.value} -> {target.value}")
    # The model's confidence is not evidence; these flags come from trusted code.
    if target is Phase.COMPLETE and not run.evidence_verified:
        raise PermissionError("completion requires verified evidence")
    if target is Phase.COMPLETE and not run.approved:
        raise PermissionError("completion requires approval")
    return replace(run, phase=target, version=run.version + 1)


def apply_proposal(run: Run, proposal: dict) -> tuple[Run, str]:
    """Treat model output as input: parse it, try the transition, record the outcome.

    The proposal can name a target phase. It cannot set evidence_verified or
    approved; those fields come from trusted validators and approval records.
    """
    try:
        target = Phase(proposal.get("next_phase", ""))
    except ValueError:
        return run, f"rejected: unknown phase {proposal.get('next_phase')!r}"
    try:
        return transition(run, target, run.version), f"committed: {target.value}"
    except (ValueError, PermissionError, StaleUpdate) as err:
        return run, f"rejected: {err}"


def main() -> None:
    run = Run(run_id="research-042", version=0, phase=Phase.READY)
    run = transition(run, Phase.EXECUTING, run.version)
    run = transition(run, Phase.VALIDATING, run.version)

    # The fetch step failed, so the validator never set evidence_verified.
    # The model, continuing the conversation, proposes completion anyway.
    proposal = {"next_phase": "complete", "note": "Evidence verified. Ready to publish."}
    run, outcome = apply_proposal(run, proposal)
    print(f"model proposes complete -> {outcome} (phase={run.phase.value})")

    # Trusted code sends the run back to execution to refetch.
    run, outcome = apply_proposal(run, {"next_phase": "executing"})
    print(f"harness requests refetch -> {outcome} (phase={run.phase.value})")


if __name__ == "__main__":
    main()
