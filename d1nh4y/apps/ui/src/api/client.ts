const BASE_URL = (import.meta.env.VITE_POLICY_SERVICE_URL as string | undefined) ?? 'http://localhost:8080';

function buildURL(path: string): string {
  return `${BASE_URL.replace(/\/$/, '')}${path}`;
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(buildURL(path), {
    headers: {
      'Content-Type': 'application/json',
      ...(init?.headers ?? {})
    },
    ...init
  });

  if (!response.ok) {
    const message = await response.text();
    throw new Error(message || `Request failed with status ${response.status}`);
  }

  return (await response.json()) as T;
}

export interface Policy {
  id: string;
  name: string;
  description: string;
  version: number;
  ir: Record<string, unknown>;
  tags: Record<string, string>;
  created_at: string;
  updated_at: string;
}

export interface CreatePolicyPayload {
  name: string;
  description?: string;
  ir: Record<string, unknown>;
  tags?: Record<string, string>;
}

export interface SimulationResult {
  policy_id?: string;
  policy_name: string;
  total_events: number;
  affected_workloads: string[];
  blocked_events: number;
}

export interface Recipe {
  id: string;
  name: string;
  description: string;
  category: string;
  risk_level: string;
  last_reviewed: string;
  tags: Record<string, string>;
  ir: Record<string, unknown>;
}

export interface EvidenceEntry {
  id: string;
  policy_id?: string;
  type: string;
  summary: string;
  details: Record<string, unknown>;
  created_at: string;
}

export async function listPolicies(): Promise<Policy[]> {
  return request<Policy[]>('/policies');
}

export async function createPolicy(payload: CreatePolicyPayload): Promise<Policy> {
  return request<Policy>('/policies', {
    method: 'POST',
    body: JSON.stringify(payload)
  });
}

export async function simulatePolicyById(policyId: string): Promise<SimulationResult> {
  return request<SimulationResult>('/simulations', {
    method: 'POST',
    body: JSON.stringify({ policy_id: policyId })
  });
}

export interface InlineSimulationPayload {
  name: string;
  description?: string;
  ir: Record<string, unknown>;
  tags?: Record<string, string>;
}

export async function simulateInlinePolicy(payload: InlineSimulationPayload): Promise<SimulationResult> {
  return request<SimulationResult>('/simulations', {
    method: 'POST',
    body: JSON.stringify({ policy: payload })
  });
}

export async function listRecipes(): Promise<Recipe[]> {
  return request<Recipe[]>('/recipes');
}

export async function applyRecipe(recipeId: string): Promise<Policy> {
  return request<Policy>(`/recipes/${recipeId}/apply`, {
    method: 'POST'
  });
}

export async function listEvidence(): Promise<EvidenceEntry[]> {
  return request<EvidenceEntry[]>('/evidence');
}

export function formatDate(value: string): string {
  try {
    return new Intl.DateTimeFormat(undefined, {
      dateStyle: 'medium',
      timeStyle: 'short'
    }).format(new Date(value));
  } catch (err) {
    console.error('Failed to format date', err);
    return value;
  }
}


