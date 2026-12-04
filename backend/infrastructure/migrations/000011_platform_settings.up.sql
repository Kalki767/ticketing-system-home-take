CREATE TABLE platform_settings (
    id             BOOLEAN PRIMARY KEY DEFAULT TRUE CHECK (id),
    fee_basis_points INTEGER NOT NULL CHECK (fee_basis_points BETWEEN 0 AND 10000)
);

INSERT INTO platform_settings (fee_basis_points) VALUES (500);
