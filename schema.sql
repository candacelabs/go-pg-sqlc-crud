CREATE TABLE public.tickets (
    ticket_id text PRIMARY KEY,
    title text NOT NULL,
    evidence text NOT NULL,
    resolved boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
