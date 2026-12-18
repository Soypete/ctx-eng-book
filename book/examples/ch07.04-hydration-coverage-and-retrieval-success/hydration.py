"""Hydration coverage: compare declared context slots with usable results.

Standard library only. Hydration coverage is a metric proposed in the book,
not an industry standard. It counts slots whose results met their contract,
not network calls that returned.
"""

from dataclasses import dataclass

# Outcomes preserved for every slot. Only "satisfied" hydrates a slot, except
# that "empty" hydrates a slot whose contract says "no rows" is a valid answer.
OUTCOMES = {
    "satisfied", "empty", "not_found", "denied", "stale",
    "timeout", "error", "invalid", "excluded",
}


@dataclass(frozen=True)
class Slot:
    name: str
    required: bool
    outcome: str
    empty_ok: bool = False  # "no prior tickets" can be a complete answer

    def __post_init__(self) -> None:
        if self.outcome not in OUTCOMES:
            raise ValueError(f"{self.name}: unknown outcome {self.outcome!r}")

    @property
    def hydrated(self) -> bool:
        return self.outcome == "satisfied" or (self.outcome == "empty" and self.empty_ok)


def call_success_rate(slots: list[Slot]) -> tuple[int, int]:
    """The misleading number: any call that came back with data counts as success."""
    returned = {"satisfied", "empty", "not_found", "stale", "invalid", "excluded"}
    return sum(s.outcome in returned for s in slots), len(slots)


def coverage(slots: list[Slot], required: bool) -> tuple[int, int]:
    # (hydrated, expected): keep both numbers, not a percentage
    selected = [s for s in slots if s.required is required]
    return sum(s.hydrated for s in selected), len(selected)


def decide(slots: list[Slot]) -> str:
    # Policy decides. A missing required slot stops the request.
    req_hit, req_total = coverage(slots, required=True)
    if req_hit < req_total:
        return "stop"
    opt_hit, opt_total = coverage(slots, required=False)
    return "degrade" if opt_hit < opt_total else "proceed"


def capability_note(slots: list[Slot]) -> list[str]:
    """What the model is told: missing optional context, not infrastructure detail."""
    return [
        f"{s.name} unavailable; do not make claims based on it."
        for s in slots
        if not s.required and not s.hydrated
    ]


def refund_example() -> list[Slot]:
    # Every call returned. The policy response was well-formed JSON with no
    # current refund rule in it, so it failed semantic validation.
    return [
        Slot("identity.customer", True, "satisfied"),
        Slot("order.current_state", True, "satisfied"),
        Slot("policy.refund_rule", True, "invalid"),
        Slot("support.related_cases", False, "satisfied"),
    ]


if __name__ == "__main__":
    slots = refund_example()
    print("calls returned:   %d/%d" % call_success_rate(slots))
    print("required covered: %d/%d" % coverage(slots, required=True))
    print("optional covered: %d/%d" % coverage(slots, required=False))
    for s in slots:
        kind = "required" if s.required else "optional"
        print(f"  {s.name:<24} {kind:<9} {s.outcome}")
    print("decision:", decide(slots))
