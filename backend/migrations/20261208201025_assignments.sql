-- +goose Up
-- Who is on a duty (operators, across the club) or on a hole (greenskeepers). Each is a standing
-- list of people plus changes for a single day, and a day's change replaces the standing list.
-- A change with nobody on it means "Not assigned" that day. Past days are locked and the two-week
-- window is enforced by the server, not here.
-- Nothing is kept about a deleted person: their standing rows and their place on a change go, and
-- the change itself stays, so the day does not quietly go back to the standing list.

CREATE TABLE duty_standing (
    duty_id UUID NOT NULL,
    user_id UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT duty_standing_pkey PRIMARY KEY (duty_id, user_id),
    CONSTRAINT duty_standing_duty_id_fkey FOREIGN KEY (duty_id) REFERENCES duties(id) ON DELETE CASCADE,
    CONSTRAINT duty_standing_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE duty_day_overrides (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    assign_date DATE NOT NULL,
    duty_id UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT duty_day_overrides_unique_per_day UNIQUE (assign_date, duty_id),
    CONSTRAINT duty_day_overrides_duty_id_fkey FOREIGN KEY (duty_id) REFERENCES duties(id) ON DELETE CASCADE
);

CREATE TABLE duty_day_override_people (
    override_id UUID NOT NULL,
    user_id UUID NOT NULL,
    CONSTRAINT duty_day_override_people_pkey PRIMARY KEY (override_id, user_id),
    CONSTRAINT duty_day_override_people_override_id_fkey FOREIGN KEY (override_id) REFERENCES duty_day_overrides(id) ON DELETE CASCADE,
    CONSTRAINT duty_day_override_people_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE hole_standing (
    hole_id UUID NOT NULL,
    user_id UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT hole_standing_pkey PRIMARY KEY (hole_id, user_id),
    CONSTRAINT hole_standing_hole_id_fkey FOREIGN KEY (hole_id) REFERENCES holes(id) ON DELETE CASCADE,
    CONSTRAINT hole_standing_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE hole_day_overrides (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    assign_date DATE NOT NULL,
    hole_id UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT hole_day_overrides_unique_per_day UNIQUE (assign_date, hole_id),
    CONSTRAINT hole_day_overrides_hole_id_fkey FOREIGN KEY (hole_id) REFERENCES holes(id) ON DELETE CASCADE
);

CREATE TABLE hole_day_override_people (
    override_id UUID NOT NULL,
    user_id UUID NOT NULL,
    CONSTRAINT hole_day_override_people_pkey PRIMARY KEY (override_id, user_id),
    CONSTRAINT hole_day_override_people_override_id_fkey FOREIGN KEY (override_id) REFERENCES hole_day_overrides(id) ON DELETE CASCADE,
    CONSTRAINT hole_day_override_people_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE IF EXISTS hole_day_override_people;
DROP TABLE IF EXISTS hole_day_overrides;
DROP TABLE IF EXISTS hole_standing;
DROP TABLE IF EXISTS duty_day_override_people;
DROP TABLE IF EXISTS duty_day_overrides;
DROP TABLE IF EXISTS duty_standing;
