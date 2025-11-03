import { useState } from 'react';

type Block = {
  id: string;
  label: string;
};

const initialBlocks: Block[] = [
  { id: 'event-source', label: 'Event Source' },
  { id: 'condition', label: 'Condition' },
  { id: 'action', label: 'Action' }
];

function App() {
  const [canvasBlocks, setCanvasBlocks] = useState<Block[]>([]);

  const handleAddBlock = (block: Block) => {
    setCanvasBlocks((prev) => [...prev, { ...block, id: `${block.id}-${prev.length}` }]);
  };

  return (
    <div style={{ display: 'flex', minHeight: '100vh', fontFamily: 'Inter, sans-serif' }}>
      <aside style={{ width: '260px', padding: '16px', borderRight: '1px solid #e5e7eb' }}>
        <h1 style={{ fontSize: '1.25rem', marginBottom: '12px' }}>Policy Blocks</h1>
        <ul style={{ listStyle: 'none', padding: 0, margin: 0 }}>
          {initialBlocks.map((block) => (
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
      </aside>
      <main style={{ flex: 1, padding: '24px' }}>
        <header style={{ marginBottom: '24px' }}>
          <h2 style={{ fontSize: '1.5rem', marginBottom: '8px' }}>No-Code Policy Canvas</h2>
          <p style={{ color: '#6b7280', maxWidth: '640px' }}>
            Assemble event sources, conditions, and actions to craft a draft policy. Future iterations will allow
            dragging connections between blocks and exporting to the shared policy IR.
          </p>
        </header>
        <section
          style={{
            border: '2px dashed #d1d5db',
            borderRadius: '12px',
            padding: '24px',
            minHeight: '360px',
            background: '#f9fafb'
          }}
        >
          {canvasBlocks.length === 0 ? (
            <p style={{ color: '#9ca3af' }}>Select blocks to populate the canvas.</p>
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
                    Placeholder configuration panel for this block. Hook into the policy IR schema to capture
                    parameters and validation states.
                  </p>
                </li>
              ))}
            </ul>
          )}
        </section>
      </main>
      <aside style={{ width: '320px', padding: '24px', borderLeft: '1px solid #e5e7eb', background: '#111827', color: '#f9fafb' }}>
        <h2 style={{ fontSize: '1.25rem', marginBottom: '12px' }}>Simulation Preview</h2>
        <p style={{ color: '#d1d5db' }}>
          Connect to the Python simulator to replay recent kernel events and forecast policy impact.
          Display blast radius metrics, impacted workloads, and compliance evidence summaries.
        </p>
        <div style={{ marginTop: '24px', padding: '16px', background: '#1f2937', borderRadius: '8px' }}>
          <p style={{ margin: 0, color: '#9ca3af', fontSize: '0.85rem' }}>Next steps:</p>
          <ul style={{ margin: '8px 0 0', padding: '0 0 0 16px', color: '#d1d5db', fontSize: '0.85rem' }}>
            <li>Wire policies to backend API</li>
            <li>Fetch simulation results from worker</li>
            <li>Log actions to compliance evidence service</li>
          </ul>
        </div>
      </aside>
    </div>
  );
}

export default App;

