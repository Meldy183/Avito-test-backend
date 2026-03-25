CREATE TABLE "users" (
    "user_id"    uuid PRIMARY KEY,
    "email"      text NOT NULL UNIQUE,
    "password"   text NOT NULL,
    "role"       text NOT NULL CHECK ("role" = 'admin' OR "role" = 'user'),
    "created_at" timestamptz NOT NULL DEFAULT (now())
);

CREATE TABLE "rooms" (
    "room_id"     uuid PRIMARY KEY,
    "name"        text NOT NULL,
    "description" text,
    "capacity"    integer,
    "created_at"  timestamptz NOT NULL DEFAULT (now())
);

CREATE TABLE "schedules" (
    "schedule_id"  uuid PRIMARY KEY,
    "room_id"      uuid NOT NULL UNIQUE,
    "days_of_week" integer[] NOT NULL,
    "start_time"   text NOT NULL,
    "end_time"     text NOT NULL
);

CREATE TABLE "slots" (
    "slot_id" uuid PRIMARY KEY,
    "room_id" uuid NOT NULL,
    "start"   timestamptz NOT NULL,
    "end"     timestamptz NOT NULL
);

CREATE TABLE "bookings" (
    "booking_id"      uuid PRIMARY KEY,
    "slot_id"         uuid NOT NULL,
    "user_id"         uuid NOT NULL,
    "status"          text NOT NULL CHECK ("status" = 'cancelled' OR "status" = 'active'),
    "conference_link" text,
    "created_at"      timestamptz NOT NULL DEFAULT (now())
);

CREATE INDEX ON "slots" ("room_id", "start");
CREATE INDEX ON "bookings" ("slot_id");
CREATE INDEX ON "bookings" ("user_id");

-- защита от двойного бронирования на уровне БД
CREATE UNIQUE INDEX ON "bookings" ("slot_id") WHERE "status" = 'active';

ALTER TABLE "schedules" ADD FOREIGN KEY ("room_id") REFERENCES "rooms" ("room_id") DEFERRABLE INITIALLY IMMEDIATE;
ALTER TABLE "slots"     ADD FOREIGN KEY ("room_id") REFERENCES "rooms" ("room_id") DEFERRABLE INITIALLY IMMEDIATE;
ALTER TABLE "bookings"  ADD FOREIGN KEY ("slot_id") REFERENCES "slots" ("slot_id") DEFERRABLE INITIALLY IMMEDIATE;
ALTER TABLE "bookings"  ADD FOREIGN KEY ("user_id") REFERENCES "users" ("user_id") DEFERRABLE INITIALLY IMMEDIATE;
