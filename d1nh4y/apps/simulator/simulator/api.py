from __future__ import annotations

from typing import Any, Dict, Optional

from fastapi import FastAPI, HTTPException
from pydantic import BaseModel, Field

from .core import SimulationResult, simulate_policy
from .service import load_events

app = FastAPI(title="d1nh4y Simulator", version="0.1.0")


class SimulationMetadata(BaseModel):
    id: Optional[str] = None
    name: Optional[str] = None
    description: Optional[str] = None
    tags: Dict[str, str] = Field(default_factory=dict)


class SimulationRequest(BaseModel):
    policy: Dict[str, Any] = Field(default_factory=dict)
    metadata: SimulationMetadata | None = None


class SimulationResponse(BaseModel):
    policy_name: str
    total_events: int
    affected_workloads: list[str]
    blocked_events: int


@app.get("/healthz")
def healthcheck() -> Dict[str, str]:
    return {"status": "ok"}


@app.post("/simulate", response_model=SimulationResponse)
def simulate(req: SimulationRequest) -> SimulationResponse:
    if not req.policy:
        raise HTTPException(status_code=400, detail="policy payload is required")

    events = load_events()
    policy_ir = dict(req.policy)

    if req.metadata and req.metadata.name:
        policy_ir.setdefault("name", req.metadata.name)

    result: SimulationResult = simulate_policy(policy_ir, events)
    return SimulationResponse(**result.to_dict())
