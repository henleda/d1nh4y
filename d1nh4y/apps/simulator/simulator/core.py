"""Core simulation logic for evaluating policy blast radius."""

from __future__ import annotations

from dataclasses import dataclass
from typing import Any, Dict, Iterable, List


@dataclass
class SimulationResult:
    """Aggregated effects of applying a policy to a set of events."""

    policy_name: str
    total_events: int
    affected_workloads: List[str]
    blocked_events: int

    def to_dict(self) -> Dict[str, Any]:
        return {
            "policy_name": self.policy_name,
            "total_events": self.total_events,
            "affected_workloads": self.affected_workloads,
            "blocked_events": self.blocked_events,
        }


def simulate_policy(policy_ir: Dict[str, Any], events: Iterable[Dict[str, Any]]) -> SimulationResult:
    """Rudimentary simulation that counts affected workloads and blocked events.

    Args:
        policy_ir: Policy definition as exported by the no-code builder.
        events: Iterable of kernel or telemetry events.

    Returns:
        SimulationResult summarising the blast radius.
    """

    policy_name = str(policy_ir.get("name", "unnamed-policy"))
    selectors = policy_ir.get("selectors", [])

    affected_workloads: List[str] = []
    blocked_events = 0
    total_events = 0

    for event in events:
        total_events += 1
        workload = str(event.get("workload", "unknown"))

        if _matches(event, selectors):
            blocked_events += 1
            if workload not in affected_workloads:
                affected_workloads.append(workload)

    return SimulationResult(
        policy_name=policy_name,
        total_events=total_events,
        affected_workloads=affected_workloads,
        blocked_events=blocked_events,
    )


def _matches(event: Dict[str, Any], selectors: List[Dict[str, Any]]) -> bool:
    """Check if the event matches any selector definition."""

    if not selectors:
        return False

    for selector in selectors:
        labels = selector.get("labels")
        syscall = selector.get("syscall")

        label_match = not labels or any(label in event.get("labels", []) for label in labels)
        syscall_match = not syscall or syscall == event.get("syscall")

        if label_match and syscall_match:
            return True

    return False

