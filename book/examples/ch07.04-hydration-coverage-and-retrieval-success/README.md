# ch07.04 Hydration Coverage and Retrieval Success

Companion code for the Substack post "Every Call Succeeded. The Context Didn't."

Standard-library Python (3.10+) that computes **hydration coverage**: for a task's
declared context slots, how many required and optional slots received a result that met
the slot's contract. Hydration coverage is a metric proposed in the book, not an
established standard.

- `hydration.py`: typed slot outcomes, `call_success_rate` (the misleading number),
  `coverage` as `(hydrated, expected)` pairs, a `decide` gate (proceed / degrade / stop),
  and the capability note the model receives for missing optional context.
- `test_hydration.py`: failure-injection tests. A refund plan where every call returned
  but the required policy slot is invalid, a denied optional source, a required-slot
  timeout, empty-but-valid history, an empty policy, and stale or budget-excluded results.

```sh
python3 hydration.py
python3 -m unittest -v
```

What it does not measure: relevance within a slot, retrieval recall, whether the model
used the context correctly, or whether the final action was safe. Denominators depend on
the plan version; do not compare coverage across plan versions without saying so.
