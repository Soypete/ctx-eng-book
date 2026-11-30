"""A small context assembly pipeline: plan, typed outcomes, role budgets, manifest.

Standard library only. Every source and record is invented. Token counts are
approximated by whitespace-separated words so the example has no tokenizer
dependency; a real pipeline counts with the target model's tokenizer.
"""

from __future__ import annotations

import hashlib
import json
from dataclasses import dataclass, field
from enum import Enum
from typing import Any, Callable


class Status(str, Enum):
    OK = "ok"
    EMPTY = "empty"
    DENIED = "denied"
    STALE = "stale"
    TIMEOUT = "timeout"
    INVALID = "invalid"
    ERROR = "error"


UNAVAILABLE = {Status.DENIED, Status.STALE, Status.TIMEOUT, Status.INVALID, Status.ERROR}

# Metadata the model is allowed to see. Anything else (access lists, raw
# relevance scores, internal IDs) stays in the manifest or is enforced earlier.
MODEL_LABELS = ("source", "authority", "freshness")


@dataclass(frozen=True)
class Record:
    text: str
    authority: str  # e.g. "authoritative", "historical"
    freshness: str  # e.g. "current", "stale"
    score: float = 0.0  # ranking signal; never serialized for the model
    acl: tuple[str, ...] = ()  # enforced before assembly; never serialized


@dataclass(frozen=True)
class SourceSpec:
    """One line of the retrieval plan, written by the host, not the model."""

    name: str
    required: bool
    token_budget: int
    fetch: Callable[[], list[Record]]


@dataclass
class SourceResult:
    name: str
    required: bool
    status: Status
    records: list[Record] = field(default_factory=list)
    detail: str = ""


def retrieve(spec: SourceSpec) -> SourceResult:
    """Turn whatever the adapter does into a typed outcome."""
    try:
        records = spec.fetch()
    except PermissionError:
        return SourceResult(spec.name, spec.required, Status.DENIED)
    except TimeoutError:
        return SourceResult(spec.name, spec.required, Status.TIMEOUT)
    except (TypeError, ValueError):
        return SourceResult(spec.name, spec.required, Status.INVALID)
    except Exception:  # an outer boundary: unexpected failures stay observable
        return SourceResult(spec.name, spec.required, Status.ERROR)
    if not records:
        return SourceResult(spec.name, spec.required, Status.EMPTY)
    if any(r.freshness == "stale" for r in records) and spec.required:
        return SourceResult(spec.name, spec.required, Status.STALE, records)
    return SourceResult(spec.name, spec.required, Status.OK, records)


def decide(results: list[SourceResult]) -> str:
    if any(r.required and r.status in UNAVAILABLE for r in results):
        return "stop"
    if any(r.status in UNAVAILABLE for r in results):
        return "degrade"
    return "proceed"


def tokens(text: str) -> int:
    return len(text.split())


def serialize(source: str, rec: Record) -> str:
    """Retrieved text is data: delimit it and label it from an allowlist."""
    labels = {"source": source, "authority": rec.authority, "freshness": rec.freshness}
    attrs = " ".join(f'{k}="{labels[k]}"' for k in MODEL_LABELS)
    return f"<document {attrs}>\n{rec.text}\n</document>"


def assemble(plan: list[SourceSpec], limit: int, policy_version: str) -> tuple[str, dict]:
    """Return (model context, manifest). Context is empty when the decision is stop."""
    results = [retrieve(spec) for spec in plan]
    decision = decide(results)
    manifest: dict[str, Any] = {
        "decision": decision,
        "policy_version": policy_version,
        "budget": {"limit": limit, "used": 0},
        "sources": [],
    }
    parts: list[str] = []
    used = 0
    for spec, res in zip(plan, results):
        entry: dict[str, Any] = {
            "name": res.name,
            "required": res.required,
            "status": res.status.value,
            "included": 0,
            "excluded": [],
        }
        if decision != "stop" and res.status is Status.OK:
            spent = 0
            # Rank inside the source's own reservation, so one noisy source
            # cannot spend another source's budget.
            for i, rec in sorted(enumerate(res.records), key=lambda p: -p[1].score):
                block = serialize(res.name, rec)  # labeled, delimited data
                cost = tokens(block)
                # A source can only spend its own reservation, never the policy's.
                if spent + cost > spec.token_budget or used + cost > limit:
                    entry["excluded"].append({"index": i, "reason": "budget", "score": round(rec.score, 3)})
                    continue
                parts.append(block)
                spent += cost
                used += cost
                entry["included"] += 1
        manifest["sources"].append(entry)
    manifest["budget"]["used"] = used
    context = "\n".join(parts)
    manifest["context_sha256"] = hashlib.sha256(context.encode()).hexdigest()
    return context, manifest


def concatenate(fetches: list[Callable[[], list[Record]]], limit: int) -> str:
    """The naive version: append everything, then cut at the limit."""
    words: list[str] = []
    for fetch in fetches:
        try:
            for rec in fetch():
                words.extend(rec.text.split())
        except Exception:
            pass  # a failure silently becomes nothing
    return " ".join(words[:limit])


if __name__ == "__main__":
    def policy() -> list[Record]:
        return [Record("Refunds are allowed within 30 days of delivery.", "authoritative", "current")]

    def search() -> list[Record]:
        return [
            Record(f"Ticket {n}: customer asked about a late package and was told to wait.",
                   "historical", "current", score=0.9 - n / 10)
            for n in range(6)
        ]

    def history() -> list[Record]:
        raise TimeoutError("support history did not answer")

    plan = [
        SourceSpec("refund_policy", required=True, token_budget=40, fetch=policy),
        SourceSpec("ticket_search", required=False, token_budget=40, fetch=search),
        SourceSpec("support_history", required=False, token_budget=20, fetch=history),
    ]
    ctx, man = assemble(plan, limit=80, policy_version="refund-v4")
    print(ctx)
    print(json.dumps(man, indent=2))
