CREATE TABLE users (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    email         text NOT NULL UNIQUE,
    name          text NOT NULL,
    password_hash text NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE problems (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    author_id       uuid REFERENCES users(id) ON DELETE SET NULL,
    title           text NOT NULL,
    statement_md    text NOT NULL,
    difficulty      text NOT NULL CHECK (difficulty IN ('easy', 'medium', 'hard')),
    time_limit_ms   integer NOT NULL DEFAULT 2000 CHECK (time_limit_ms > 0),
    memory_limit_mb integer NOT NULL DEFAULT 256 CHECK (memory_limit_mb > 0),
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE test_cases (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    problem_id      uuid NOT NULL REFERENCES problems(id) ON DELETE CASCADE,
    position        integer NOT NULL,
    input           text NOT NULL,
    expected_output text NOT NULL,
    is_sample       boolean NOT NULL DEFAULT false,
    UNIQUE (problem_id, position)
);

CREATE TABLE rooms (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    created_by uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title      text NOT NULL,
    problem_id uuid REFERENCES problems(id) ON DELETE SET NULL,
    language   text NOT NULL DEFAULT 'python',
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE participants (
    room_id   uuid NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    user_id   uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role      text NOT NULL CHECK (role IN ('interviewer', 'candidate', 'observer')),
    joined_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (room_id, user_id)
);
CREATE INDEX participants_user_id_idx ON participants (user_id);


CREATE TABLE sessions (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    room_id      uuid NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    status       text NOT NULL DEFAULT 'scheduled' CHECK (status IN ('scheduled', 'live', 'ended')),
    scheduled_at timestamptz,
    started_at   timestamptz,
    ended_at     timestamptz,
    created_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX sessions_room_id_idx ON sessions (room_id);


CREATE TABLE submissions (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id uuid NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
    user_id    uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    problem_id uuid REFERENCES problems(id) ON DELETE SET NULL,
    kind       text NOT NULL CHECK (kind IN ('run', 'submit')),
    language   text NOT NULL,
    code       text NOT NULL,
    verdict    text,
    results    jsonb,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX submissions_session_id_idx ON submissions (session_id, created_at);


CREATE TABLE notes (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id uuid NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
    author_id  uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    body       text NOT NULL DEFAULT '',
    version    integer NOT NULL DEFAULT 1,
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (session_id, author_id)
);



