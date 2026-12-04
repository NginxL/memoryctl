-- Optional semantic-search upgrade layer.
--
-- Apply this only if the PostgreSQL instance has the `pgvector` extension
-- available, or after installing it.

CREATE EXTENSION IF NOT EXISTS vector;

ALTER TABLE ops_memory.memory_chunks
    ADD COLUMN IF NOT EXISTS embedding vector(1536);

CREATE INDEX IF NOT EXISTS idx_memory_chunks_embedding_cosine
    ON ops_memory.memory_chunks
    USING ivfflat (embedding vector_cosine_ops)
    WITH (lists = 100);

-- Example hybrid retrieval shape:
-- 1. filter by project / type / status
-- 2. score lexical relevance from `chunk_search`
-- 3. score semantic similarity from `embedding <=> $query_embedding`
-- 4. blend both scores in application code or in SQL
