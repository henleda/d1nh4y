from simulator.core import simulate_policy
from simulator.service import load_events


def test_simulate_policy_counts_events() -> None:
    events = load_events()
    policy_ir = {
        "name": "restrict-sensitive-syscalls",
        "selectors": [{"labels": ["pci"], "syscall": "open"}],
        "actions": [{"type": "block"}],
    }

    result = simulate_policy(policy_ir, events)

    assert result.policy_name == "restrict-sensitive-syscalls"
    assert result.total_events == len(events)
    assert result.blocked_events == 1
    assert result.affected_workloads == ["payments-api"]


def test_simulate_policy_no_selectors_blocks_nothing() -> None:
    events = load_events()
    policy_ir = {"name": "noop", "selectors": [], "actions": []}

    result = simulate_policy(policy_ir, events)

    assert result.policy_name == "noop"
    assert result.blocked_events == 0
    assert result.affected_workloads == []

