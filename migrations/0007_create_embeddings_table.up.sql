CREATE TABLE IF NOT EXISTS embeddings (
    id SERIAL PRIMARY KEY,
    note_id INTEGER REFERENCES notes(id) ON DELETE CASCADE,
    embedding vector(5), -- typical dimension for OpenAI embeddings
    created_at TIMESTAMP DEFAULT NOW()
);

