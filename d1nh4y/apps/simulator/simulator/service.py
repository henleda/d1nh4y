"""High-level orchestration for simulation workflows."""

from __future__ import annotations

import json
from pathlib import Path
from typing import Any, Dict, Iterable

from .core import SimulationResult, simulate_policy


DATA_PATH = Path(__file__).resolve().parent / "data" / "sample_events.json"


def load_events(path: Path = DATA_PATH) -> Iterable[Dict[str, Any]]:
    with path.open("r", encoding="utf-8") as f:
        return json.load(f)


def run_demo() -> SimulationResult:
    events = load_events()

    policy_ir = {
        "name": "restrict-sensitive-syscalls",
        "selectors": [
            {"labels": ["pci"], "syscall": "open"},
        ],
        "actions": [
            {"type": "block"},
        ],
    }

    return simulate_policy(policy_ir, events)

