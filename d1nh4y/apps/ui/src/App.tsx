import { useEffect, useMemo, useState } from 'react';
import {
  applyRecipe,
  createPolicy,
  formatDate,
  listEvidence,
  listPolicies,
  listRecipes,
  simulateInlinePolicy,
  simulatePolicyById,
  type EvidenceEntry,
  type Policy,
  type Recipe,
  type SimulationResult
} from './api/client';

type BlockType = 'event-source' | 'condition' | 'action';

type Block = {
  id: string;
  label: string;
  type: BlockType;
};

const palette: Block[] = [
  { id: 'event-source', label: 'Event Source', type: 'event-source' },
  { id: 'condition', label: 'Condition', type: 'condition' },
  { id: 'action', label: 'Action', type: 'action' }
];

function createCanvasBlock(block: Block): Block {
  return {
    ...block,
    id: `${block.type}-${Date.now()}-${Math.floor(Math.random() * 10_000)}`
  };
}

interface StatusMessage {
  tone: 'success' | 'error';
  text: string;
}

const demoChecklist: Array<{ title: string; detail: string }> = [
  {
    title: '1. Outline the policy intent',
    detail: 'Add blocks on the canvas and describe the control in plain language so stakeholders stay aligned.'
  },
  {
    title: '2. Run an inline simulation',
    detail: 'Use the draft simulator to estimate blast radius before anything is published.'
  },
  {
    title: '3. Publish or apply a recipe',
    detail: 'Promote the policy via the Go service or import a trusted recipe for a fast path to enforcement.'
  },
  {
    title: '4. Review evidence trail',
    detail: 'Share the automatically captured evidence log with compliance reviewers and auditors.'
  }
];

function buildDraftPayload(
  name: string,
  description: string,
  blocks: Block[]
) {
  const trimmedName = name.trim() || 'untitled-policy';
  const selectors: Array<Record<string, unknown>> = [];
  const actions: Array<Record<string, unknown>> = [];

  const hasEvent = blocks.some((block) => block.type === 'event-source');
  const hasCondition = blocks.some((block) => block.type === 'condition');
  const actionBlocks = blocks.filter((block) => block.type === 'action');

  selectors.push({
    labels: hasEvent ? ['pci'] : ['default'],
    ...(hasCondition ? { syscall: 'open' } : {})
  });

  if (actionBlocks.length > 0) {
    actions.push({ type: 'block', mode: actionBlocks.length > 1 ? 'enforce' : 'audit' });
  } else {
    actions.push({ type: 'observe' });
  }

  return {
    name: trimmedName,
    description,
    ir: {
      name: trimmedName,
      selectors,
      actions
    },
    tags: {
      source: 'ui-builder'
    }
  };
}

function App() {
  const [policies, setPolicies] = useState<Policy[]>([]);
  const [policiesLoading, setPoliciesLoading] = useState(false);
  const [policiesError, setPoliciesError] = useState<string | null>(null);
  const [selectedPolicyId, setSelectedPolicyId] = useState<string | null>(null);

  const [canvasBlocks, setCanvasBlocks] = useState<Block[]>([]);
  const [draftName, setDraftName] = useState('New Policy');
  const [draftDescription, setDraftDescription] = useState('');

  const [isSavingDraft, setIsSavingDraft] = useState(false);
  const [isSimulatingDraft, setIsSimulatingDraft] = useState(false);
  const [isSimulatingStored, setIsSimulatingStored] = useState(false);

  const [recipes, setRecipes] = useState<Recipe[]>([]);
  const [recipesLoading, setRecipesLoading] = useState(false);
  const [recipesError, setRecipesError] = useState<string | null>(null);
  const [applyingRecipeId, setApplyingRecipeId] = useState<string | null>(null);
  const [simulatingRecipeId, setSimulatingRecipeId] = useState<string | null>(null);

  const [evidenceEntries, setEvidenceEntries] = useState<EvidenceEntry[]>([]);
  const [evidenceLoading, setEvidenceLoading] = useState(false);
  const [evidenceError, setEvidenceError] = useState<string | null>(null);

  const [simulationResult, setSimulationResult] = useState<SimulationResult | null>(null);
  const [simulationSource, setSimulationSource] = useState<'draft' | 'stored' | 'recipe' | null>(null);
  const [statusMessage, setStatusMessage] = useState<StatusMessage | null>(null);

  const selectedPolicy = useMemo(
    () => policies.find((policy) => policy.id === selectedPolicyId) ?? null,
    [policies, selectedPolicyId]
  );

  useEffect(() => {
    void loadPolicies();
    void loadRecipes();
    void loadEvidence();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  async function loadPolicies(preferredId?: string) {
    setPoliciesLoading(true);
    setPoliciesError(null);

    try {
      const data = await listPolicies();
      setPolicies(data);

      const nextSelected = preferredId
        ? preferredId
        : selectedPolicyId && data.some((policy) => policy.id === selectedPolicyId)
        ? selectedPolicyId
        : data[0]?.id ?? null;

      setSelectedPolicyId(nextSelected);
    } catch (error) {
      console.error('Failed to load policies', error);
      setPoliciesError(error instanceof Error ? error.message : 'Failed to load policies');
    } finally {
      setPoliciesLoading(false);
    }
  }

  async function loadRecipes() {
    setRecipesLoading(true);
    setRecipesError(null);

    try {
      const data = await listRecipes();
      setRecipes(data);
    } catch (error) {
      console.error('Failed to load recipes', error);
      setRecipesError(error instanceof Error ? error.message : 'Failed to load recipes');
    } finally {
      setRecipesLoading(false);
    }
  }

  async function loadEvidence() {
    setEvidenceLoading(true);
    setEvidenceError(null);

    try {
      const data = await listEvidence();
      setEvidenceEntries(data);
    } catch (error) {
      console.error('Failed to load evidence', error);
      setEvidenceError(error instanceof Error ? error.message : 'Failed to load evidence');
    } finally {
      setEvidenceLoading(false);
    }
  }

  const draftSummary = useMemo(() => buildDraftPayload(draftName, draftDescription, canvasBlocks), [
    draftName,
    draftDescription,
    canvasBlocks
  ]);

  const handleAddBlock = (block: Block) => {
    setCanvasBlocks((prev) => [...prev, createCanvasBlock(block)]);
  };

  const handleResetCanvas = () => {
    setCanvasBlocks([]);
  };

  const handleSaveDraft = async () => {
    setStatusMessage(null);
    setIsSavingDraft(true);

    try {
      const created = await createPolicy({
        name: draftSummary.name,
        description: draftSummary.description,
        ir: draftSummary.ir,
        tags: draftSummary.tags
      });

      setStatusMessage({ tone: 'success', text: `Policy "${created.name}" saved` });
      setSimulationResult(null);
      await loadPolicies(created.id);
      await loadEvidence();
    } catch (error) {
      console.error('Failed to save policy', error);
      setStatusMessage({
        tone: 'error',
        text: error instanceof Error ? error.message : 'Failed to save policy'
      });
    } finally {
      setIsSavingDraft(false);
    }
  };

  const handleSimulateDraft = async () => {
    setStatusMessage(null);
    setIsSimulatingDraft(true);

    try {
      const result = await simulateInlinePolicy(draftSummary);
      setSimulationResult(result);
      setSimulationSource('draft');
      setStatusMessage({ tone: 'success', text: 'Draft simulation completed' });
      await loadEvidence();
    } catch (error) {
      console.error('Failed to simulate draft', error);
      setStatusMessage({
        tone: 'error',
        text: error instanceof Error ? error.message : 'Failed to simulate draft policy'
      });
    } finally {
      setIsSimulatingDraft(false);
    }
  };

  const handleSimulateStored = async () => {
    if (!selectedPolicyId) {
      setStatusMessage({ tone: 'error', text: 'Select a policy first' });
      return;
    }

    setStatusMessage(null);
    setIsSimulatingStored(true);

    try {
      const result = await simulatePolicyById(selectedPolicyId);
      setSimulationResult(result);
      setSimulationSource('stored');
      setStatusMessage({ tone: 'success', text: 'Policy simulation completed' });
      await loadEvidence();
    } catch (error) {
      console.error('Failed to simulate stored policy', error);
      setStatusMessage({
        tone: 'error',
        text: error instanceof Error ? error.message : 'Failed to simulate policy'
      });
    } finally {
      setIsSimulatingStored(false);
    }
  };

  const handleSimulateRecipe = async (recipe: Recipe) => {
    setStatusMessage(null);
    setSimulatingRecipeId(recipe.id);

    try {
      const result = await simulateInlinePolicy({
        name: recipe.name,
        description: recipe.description,
        ir: recipe.ir,
        tags: recipe.tags
      });
      setSimulationResult(result);
      setSimulationSource('recipe');
      setStatusMessage({ tone: 'success', text: `Recipe "${recipe.name}" simulation completed` });
      await loadEvidence();
    } catch (error) {
      console.error('Failed to simulate recipe', error);
      setStatusMessage({
        tone: 'error',
        text: error instanceof Error ? error.message : 'Failed to simulate recipe'
      });
    } finally {
      setSimulatingRecipeId(null);
    }
  };

  const handleApplyRecipe = async (recipe: Recipe) => {
    setStatusMessage(null);
    setApplyingRecipeId(recipe.id);

    try {
      const created = await applyRecipe(recipe.id);
      setStatusMessage({ tone: 'success', text: `Applied recipe "${recipe.name}"` });
      await loadPolicies(created.id);
      await loadEvidence();
    } catch (error) {
      console.error('Failed to apply recipe', error);
      setStatusMessage({
        tone: 'error',
        text: error instanceof Error ? error.message : 'Failed to apply recipe'
      });
    } finally {
      setApplyingRecipeId(null);
    }
  };

  return (
    <div style={{ display: 'flex', minHeight: '100vh', fontFamily: 'Inter, sans-serif' }}>
      <aside
        style={{
          width: '280px',
          padding: '16px',
          borderRight: '1px solid #e5e7eb',
          background: '#f9fafb'
        }}
      >
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
          <h1 style={{ fontSize: '1.25rem', marginBottom: '12px' }}>Policies</h1>
          <button
            type="button"
            onClick={() => loadPolicies()}
            style={{
              padding: '6px 10px',
              borderRadius: '6px',
              border: '1px solid #d1d5db',
              background: '#fff',
              cursor: 'pointer'
            }}
          >
            Refresh
          </button>
        </div>
        {policiesLoading && <p style={{ color: '#6b7280' }}>Loading policies…</p>}
        {policiesError && <p style={{ color: '#dc2626' }}>{policiesError}</p>}
        {!policiesLoading && policies.length === 0 && (
          <p style={{ color: '#6b7280' }}>No policies yet. Save one from the builder.</p>
        )}
        <ul style={{ listStyle: 'none', padding: 0, margin: 0 }}>
          {policies.map((policy) => (
            <li
              key={policy.id}
              style={{
                marginBottom: '12px',
                padding: '12px',
                borderRadius: '8px',
                border: policy.id === selectedPolicyId ? '2px solid #6366f1' : '1px solid #d1d5db',
                background: '#fff'
              }}
            >
              <button
                type="button"
                onClick={() => setSelectedPolicyId(policy.id)}
                style={{
                  background: 'transparent',
                  border: 'none',
                  padding: 0,
                  margin: 0,
                  textAlign: 'left',
                  width: '100%',
                  cursor: 'pointer'
                }}
              >
                <strong style={{ display: 'block', marginBottom: '4px' }}>{policy.name}</strong>
                <span style={{ color: '#6b7280', fontSize: '0.85rem' }}>{formatDate(policy.created_at)}</span>
              </button>
            </li>
          ))}
        </ul>
      </aside>
      <main style={{ flex: 1, padding: '24px' }}>
        <header style={{ marginBottom: '24px' }}>
          <h2 style={{ fontSize: '1.5rem', marginBottom: '8px' }}>Policy Builder</h2>
          <p style={{ color: '#6b7280', maxWidth: '720px' }}>
            Assemble a policy draft using building blocks, simulate the blast radius against recent kernel events, and
            publish the policy to the Go backend. The draft IR is generated automatically based on the blocks you add.
          </p>
        </header>

        {statusMessage && (
          <div
            style={{
              marginBottom: '16px',
              padding: '12px 16px',
              borderRadius: '8px',
              color: statusMessage.tone === 'error' ? '#b91c1c' : '#065f46',
              background: statusMessage.tone === 'error' ? '#fee2e2' : '#d1fae5'
            }}
          >
            {statusMessage.text}
          </div>
        )}

        <section
          style={{
            display: 'grid',
            gridTemplateColumns: 'repeat(auto-fit, minmax(280px, 1fr))',
            gap: '24px'
          }}
        >
          <div>
            <h3 style={{ fontSize: '1.1rem', marginBottom: '12px' }}>Policy Metadata</h3>
            <label style={{ display: 'block', marginBottom: '12px' }}>
              <span style={{ display: 'block', marginBottom: '4px', color: '#374151', fontWeight: 600 }}>Name</span>
              <input
                value={draftName}
                onChange={(event) => setDraftName(event.target.value)}
                placeholder="Workload guardrail"
                style={{
                  width: '100%',
                  padding: '10px 12px',
                  borderRadius: '6px',
                  border: '1px solid #d1d5db'
                }}
              />
            </label>
            <label style={{ display: 'block', marginBottom: '12px' }}>
              <span style={{ display: 'block', marginBottom: '4px', color: '#374151', fontWeight: 600 }}>
                Description
              </span>
              <textarea
                value={draftDescription}
                onChange={(event) => setDraftDescription(event.target.value)}
                placeholder="Outline the intent and enforcement scope"
                rows={4}
                style={{
                  width: '100%',
                  padding: '10px 12px',
                  borderRadius: '6px',
                  border: '1px solid #d1d5db',
                  resize: 'vertical'
                }}
              />
            </label>
          </div>

          <div>
            <h3 style={{ fontSize: '1.1rem', marginBottom: '12px' }}>Blocks</h3>
            <ul style={{ listStyle: 'none', padding: 0, margin: 0 }}>
              {palette.map((block) => (
                <li key={block.id} style={{ marginBottom: '12px' }}>
                  <button
                    type="button"
                    onClick={() => handleAddBlock(block)}
                    style={{
                      width: '100%',
                      padding: '10px 12px',
                      borderRadius: '6px',
                      border: '1px solid #d1d5db',
                      background: '#fff',
                      cursor: 'pointer',
                      textAlign: 'left'
                    }}
                  >
                    {block.label}
                  </button>
                </li>
              ))}
            </ul>
            <button
              type="button"
              onClick={handleResetCanvas}
              style={{
                marginTop: '8px',
                width: '100%',
                padding: '8px 12px',
                borderRadius: '6px',
                border: '1px solid #d1d5db',
                background: '#f9fafb',
                cursor: 'pointer'
              }}
            >
              Reset Canvas
            </button>
          </div>
        </section>

        <section
          style={{
            marginTop: '24px',
            border: '2px dashed #d1d5db',
            borderRadius: '12px',
            padding: '24px',
            minHeight: '280px',
            background: '#f9fafb'
          }}
        >
          {canvasBlocks.length === 0 ? (
            <p style={{ color: '#9ca3af' }}>Add blocks to shape the policy logic.</p>
          ) : (
            <ul style={{ listStyle: 'none', padding: 0, margin: 0 }}>
              {canvasBlocks.map((block) => (
                <li
                  key={block.id}
                  style={{
                    marginBottom: '16px',
                    padding: '16px',
                    borderRadius: '8px',
                    background: '#fff',
                    boxShadow: '0 1px 2px rgba(0,0,0,0.08)'
                  }}
                >
                  <strong>{block.label}</strong>
                  <p style={{ margin: '8px 0 0', color: '#6b7280', fontSize: '0.9rem' }}>
                    Placeholder configuration panel for the {block.label.toLowerCase()} block. Future iterations will
                    capture granular parameters that map directly to the shared policy IR.
                  </p>
                </li>
              ))}
            </ul>
          )}
        </section>

        <div style={{ display: 'flex', gap: '12px', marginTop: '24px' }}>
          <button
            type="button"
            onClick={handleSimulateDraft}
            disabled={isSimulatingDraft}
            style={{
              padding: '12px 18px',
              borderRadius: '8px',
              border: 'none',
              background: isSimulatingDraft ? '#9ca3af' : '#6366f1',
              color: '#fff',
              cursor: isSimulatingDraft ? 'wait' : 'pointer'
            }}
          >
            {isSimulatingDraft ? 'Simulating…' : 'Simulate Draft'}
          </button>
          <button
            type="button"
            onClick={handleSaveDraft}
            disabled={isSavingDraft}
            style={{
              padding: '12px 18px',
              borderRadius: '8px',
              border: '1px solid #d1d5db',
              background: isSavingDraft ? '#e5e7eb' : '#fff',
              color: '#111827',
              cursor: isSavingDraft ? 'wait' : 'pointer'
            }}
          >
            {isSavingDraft ? 'Saving…' : 'Save Policy'}
          </button>
        </div>

        <section
          style={{
            marginTop: '32px',
            border: '1px solid #e5e7eb',
            borderRadius: '12px',
            padding: '24px',
            background: '#ffffff'
          }}
        >
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '16px' }}>
            <h3 style={{ fontSize: '1.25rem' }}>Curated Recipes</h3>
            {recipesLoading && <span style={{ color: '#6b7280', fontSize: '0.9rem' }}>Fetching catalog…</span>}
          </div>
          {recipesError && <p style={{ color: '#b91c1c' }}>{recipesError}</p>}
          {!recipesLoading && recipes.length === 0 ? (
            <p style={{ color: '#6b7280' }}>No recipes available right now. Refresh to try again.</p>
          ) : (
            <div
              style={{
                display: 'grid',
                gridTemplateColumns: 'repeat(auto-fit, minmax(260px, 1fr))',
                gap: '18px'
              }}
            >
              {recipes.map((recipe) => (
                <article
                  key={recipe.id}
                  style={{
                    border: '1px solid #e5e7eb',
                    borderRadius: '12px',
                    padding: '18px',
                    background: '#f9fafb',
                    display: 'flex',
                    flexDirection: 'column',
                    gap: '12px'
                  }}
                >
                  <div>
                    <h4 style={{ margin: 0, fontSize: '1.1rem' }}>{recipe.name}</h4>
                    <p style={{ margin: '6px 0 0', color: '#4b5563', fontSize: '0.95rem' }}>{recipe.description}</p>
                  </div>
                  <div style={{ display: 'flex', gap: '8px', flexWrap: 'wrap' }}>
                    <Tag label={recipe.category} tone="default" />
                    <Tag
                      label={`Risk: ${recipe.risk_level}`}
                      tone={recipe.risk_level === 'high' ? 'danger' : 'default'}
                    />
                    <Tag label={`Reviewed ${formatDate(recipe.last_reviewed)}`} tone="muted" />
                  </div>
                  <div style={{ display: 'flex', gap: '8px', flexWrap: 'wrap' }}>
                    {Object.entries(recipe.tags).map(([key, value]) => (
                      <Tag key={`${recipe.id}-${key}`} label={`${key}: ${value}`} tone="muted" />
                    ))}
                  </div>
                  <div style={{ display: 'flex', gap: '8px', marginTop: 'auto' }}>
                    <button
                      type="button"
                      onClick={() => handleSimulateRecipe(recipe)}
                      disabled={simulatingRecipeId === recipe.id}
                      style={{
                        flex: 1,
                        padding: '10px 12px',
                        borderRadius: '6px',
                        border: '1px solid #2563eb',
                        background: '#ffffff',
                        color: '#2563eb',
                        cursor: simulatingRecipeId === recipe.id ? 'wait' : 'pointer'
                      }}
                    >
                      {simulatingRecipeId === recipe.id ? 'Simulating…' : 'Simulate'}
                    </button>
                    <button
                      type="button"
                      onClick={() => handleApplyRecipe(recipe)}
                      disabled={applyingRecipeId === recipe.id}
                      style={{
                        flex: 1,
                        padding: '10px 12px',
                        borderRadius: '6px',
                        border: 'none',
                        background: '#047857',
                        color: '#ffffff',
                        cursor: applyingRecipeId === recipe.id ? 'wait' : 'pointer',
                        opacity: applyingRecipeId === recipe.id ? 0.85 : 1
                      }}
                    >
                      {applyingRecipeId === recipe.id ? 'Applying…' : 'Apply'}
                    </button>
                  </div>
                </article>
              ))}
            </div>
          )}
        </section>
      </main>
      <aside
        style={{
          width: '320px',
          padding: '24px',
          borderLeft: '1px solid #e5e7eb',
          background: '#111827',
          color: '#f9fafb'
        }}
      >
        <h2 style={{ fontSize: '1.25rem', marginBottom: '12px' }}>Simulation & Details</h2>
        {selectedPolicy ? (
          <div style={{ marginBottom: '24px' }}>
            <h3 style={{ fontSize: '1rem', marginBottom: '6px' }}>{selectedPolicy.name}</h3>
            <p style={{ color: '#9ca3af', marginBottom: '4px' }}>{selectedPolicy.description || 'No description'}</p>
            <p style={{ color: '#9ca3af', marginBottom: '4px' }}>Version {selectedPolicy.version}</p>
            <p style={{ color: '#9ca3af' }}>Updated {formatDate(selectedPolicy.updated_at)}</p>
            <button
              type="button"
              onClick={handleSimulateStored}
              disabled={isSimulatingStored}
              style={{
                marginTop: '12px',
                padding: '10px 14px',
                borderRadius: '6px',
                border: '1px solid #4c51bf',
                background: isSimulatingStored ? '#4c51bf' : '#6366f1',
                color: '#fff',
                cursor: isSimulatingStored ? 'wait' : 'pointer'
              }}
            >
              {isSimulatingStored ? 'Running…' : 'Simulate Stored Policy'}
            </button>
          </div>
        ) : (
          <p style={{ color: '#9ca3af' }}>Select a saved policy from the list to view details and run simulations.</p>
        )}

        <div style={{ marginTop: '24px', padding: '16px', background: '#1f2937', borderRadius: '8px' }}>
          <p style={{ margin: 0, color: '#9ca3af', fontSize: '0.85rem' }}>Simulation source:</p>
          <p style={{ margin: '4px 0 12px', fontSize: '0.95rem' }}>
            {simulationSource === 'draft' && 'Draft (unsaved canvas)'}
            {simulationSource === 'stored' && 'Stored policy'}
            {simulationSource === 'recipe' && 'Applied recipe (marketplace)'}
            {!simulationSource && 'No simulation executed yet'}
          </p>

          {simulationResult ? (
            <ul style={{ listStyle: 'none', padding: 0, margin: 0, fontSize: '0.95rem' }}>
              <li style={{ marginBottom: '6px' }}>
                <strong>Total events:</strong> {simulationResult.total_events}
              </li>
              <li style={{ marginBottom: '6px' }}>
                <strong>Blocked events:</strong> {simulationResult.blocked_events}
              </li>
              <li style={{ marginBottom: '6px' }}>
                <strong>Affected workloads:</strong>{' '}
                {simulationResult.affected_workloads.length > 0
                  ? simulationResult.affected_workloads.join(', ')
                  : 'None'}
              </li>
            </ul>
          ) : (
            <p style={{ color: '#9ca3af', fontSize: '0.9rem' }}>
              Run a simulation to view blast-radius metrics and impacted workloads.
            </p>
          )}
        </div>

        <div style={{ marginTop: '24px', padding: '18px', background: '#1f2937', borderRadius: '8px' }}>
          <h3 style={{ fontSize: '1rem', marginBottom: '10px' }}>Evidence Timeline</h3>
          {evidenceError && <p style={{ color: '#f87171' }}>{evidenceError}</p>}
          {evidenceLoading ? (
            <p style={{ color: '#9ca3af' }}>Loading evidence…</p>
          ) : evidenceEntries.length === 0 ? (
            <p style={{ color: '#9ca3af' }}>No evidence captured yet. Publish or simulate to generate records.</p>
          ) : (
            <ul style={{ listStyle: 'none', padding: 0, margin: 0, display: 'flex', flexDirection: 'column', gap: '12px' }}>
              {evidenceEntries.slice(0, 6).map((entry) => (
                <li key={entry.id} style={{ background: '#111827', padding: '12px', borderRadius: '6px' }}>
                  <strong style={{ display: 'block', fontSize: '0.95rem', marginBottom: '4px' }}>{entry.summary}</strong>
                  <span style={{ color: '#9ca3af', fontSize: '0.8rem' }}>
                    {entry.type.replace(/_/g, ' ')} · {formatDate(entry.created_at)}
                  </span>
                  {entry.details && Object.keys(entry.details).length > 0 && (
                    <ul style={{ margin: '8px 0 0', paddingLeft: '16px', color: '#d1d5db', fontSize: '0.85rem' }}>
                      {Object.entries(entry.details).map(([key, value]) => (
                        <li key={`${entry.id}-${key}`}>{key}: {formatDetailValue(value)}</li>
                      ))}
                    </ul>
                  )}
                </li>
              ))}
            </ul>
          )}
        </div>

        <div style={{ marginTop: '24px', padding: '18px', background: '#1f2937', borderRadius: '8px' }}>
          <h3 style={{ fontSize: '1rem', marginBottom: '10px' }}>Demo Walkthrough</h3>
          <ul style={{ margin: 0, paddingLeft: '18px', color: '#d1d5db', fontSize: '0.9rem', display: 'flex', flexDirection: 'column', gap: '8px' }}>
            {demoChecklist.map((item) => (
              <li key={item.title}>
                <strong style={{ display: 'block', color: '#f9fafb' }}>{item.title}</strong>
                <span style={{ color: '#9ca3af' }}>{item.detail}</span>
              </li>
            ))}
          </ul>
        </div>
      </aside>
    </div>
  );
}

type TagProps = {
  label: string;
  tone: 'default' | 'muted' | 'danger';
};

function Tag({ label, tone }: TagProps) {
  const styles: Record<TagProps['tone'], { background: string; color: string }> = {
    default: { background: '#e5e7eb', color: '#111827' },
    muted: { background: '#1f2937', color: '#9ca3af' },
    danger: { background: '#fee2e2', color: '#b91c1c' }
  };

  const style = styles[tone];

  return (
    <span
      style={{
        display: 'inline-flex',
        alignItems: 'center',
        padding: '4px 8px',
        fontSize: '0.75rem',
        borderRadius: '999px',
        background: style.background,
        color: style.color,
        fontWeight: 600
      }}
    >
      {label}
    </span>
  );
}

function formatDetailValue(value: unknown): string {
  if (value === null || value === undefined) {
    return '';
  }
  if (typeof value === 'object') {
    try {
      return JSON.stringify(value);
    } catch (error) {
      console.error('Failed to stringify evidence detail', error);
      return '[object]';
    }
  }
  return String(value);
}

export default App;

