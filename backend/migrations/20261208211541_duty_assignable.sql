-- +goose Up
-- Whether people can be assigned to a duty. Greenskeeper tasks is not assignable, since nobody holds
-- it: whoever is on a hole answers for that hole's greenskeeper tasks. A new duty is assignable.
ALTER TABLE duties ADD COLUMN assignable BOOLEAN NOT NULL DEFAULT true;

-- +goose Down
ALTER TABLE duties DROP COLUMN assignable;
