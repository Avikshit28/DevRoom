WITH p AS (
    INSERT INTO problems (title, statement_md, difficulty, time_limit_ms)
    VALUES (
        'Sum of Two Numbers',
        E'Read two integers `a` and `b` on one line and print their sum.\n\n**Example**\n\nInput: `2 3`\n\nOutput: `5`',
        'easy',
        1000
    )
    RETURNING id
)
INSERT INTO test_cases (problem_id, position, input, expected_output, is_sample)
SELECT p.id, t.position, t.input, t.expected_output, t.is_sample
FROM p,
     (VALUES
        (1, '2 3',                   '5',          true),
        (2, '-4 10',                 '6',          false),
        (3, '1000000000 1000000000', '2000000000', false)
     ) AS t(position, input, expected_output, is_sample);