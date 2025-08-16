-- migrate:up
CREATE TABLE public.reservations (
    id UUID NOT NULL PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    room_type_id UUID NOT NULL,
    room_id UUID NOT NULL,
    guest_id UUID NOT NULL,
    start_date TIMESTAMPTZ NOT NULL,
    end_date TIMESTAMPTZ NOT NULL,
    check_in TIMESTAMPTZ,
    check_out TIMESTAMPTZ,
    status VARCHAR(64) NOT NULL
)

-- migrate:down
DROP TABLE IF EXISTS public.reservations;

