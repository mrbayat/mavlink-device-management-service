package domain

import "github.com/google/uuid"

// LegacySystemActorID is a reserved historical sentinel UUID. New rows must not use it.
var LegacySystemActorID = uuid.MustParse("01900000-0000-7000-8000-000000000001")
