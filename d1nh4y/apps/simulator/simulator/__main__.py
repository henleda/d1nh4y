"""Entry point for local simulator execution."""

from __future__ import annotations

from .service import run_demo


def main() -> None:
    result = run_demo()
    print("Policy Simulation Summary")
    print("==========================")
    print(f"Policy: {result.policy_name}")
    print(f"Total events: {result.total_events}")
    print(f"Blocked events: {result.blocked_events}")
    print("Affected workloads:")
    for workload in result.affected_workloads:
        print(f"  - {workload}")


if __name__ == "__main__":
    main()

