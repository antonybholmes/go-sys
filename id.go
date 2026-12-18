package sys

import (
	"encoding/json"
	"uuid"

	"github.com/jackc/pgx/v5/pgtype"
)

type (
	// NullEmptyUUID represents a UUID that can be null or empty.
	// If the uuid is set to the special Nil value, it is considered empty.
	NullEmptyUUID uuid.UUID
)

// --- JSON & String Serialization ---

func (u NullEmptyUUID) String() string {
	if uuid.UUID(u) == uuid.Nil() {
		return ""
	}
	return uuid.UUID(u).String()
}

func (u NullEmptyUUID) MarshalJSON() ([]byte, error) {
	if uuid.UUID(u) == uuid.Nil() {
		// need to return valid json so represent nil UUID as empty string
		return []byte(`""`), nil
	}
	return json.Marshal(uuid.UUID(u))
}

func (u *NullEmptyUUID) UnmarshalJSON(data []byte) error {
	if string(data) == `""` || string(data) == `null` {
		*u = NullEmptyUUID(uuid.Nil())
		return nil
	}

	var parsed uuid.UUID
	if err := json.Unmarshal(data, &parsed); err != nil {
		return err
	}

	*u = NullEmptyUUID(parsed)

	return nil
}

// --- pgx/v5 Database Support ---

func (u *NullEmptyUUID) ScanUUID(v pgtype.UUID) error {
	if !v.Valid {
		*u = NullEmptyUUID(uuid.Nil())
		return nil
	}
	*u = NullEmptyUUID(v.Bytes)
	return nil
}

func (u NullEmptyUUID) UUIDValue() (pgtype.UUID, error) {
	if uuid.UUID(u) == uuid.Nil() {
		return pgtype.UUID{Valid: false}, nil
	}
	return pgtype.UUID{
		Bytes: [16]byte(u),
		Valid: true,
	}, nil
}
