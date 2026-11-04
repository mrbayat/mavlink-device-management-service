package user

import (
	"strings"
	"testing"

	domuser "mavlink-device-management-service/internal/domain/user"
	pg "mavlink-device-management-service/internal/infrastructure/persistence/postgres"
)

func TestUserListQuery_NewestFirstAndLikeEscape(t *testing.T) {
	q, args := userListQuery(domuser.ListFilter{
		Role:     domuser.RoleAdmin,
		Status:   domuser.StatusActive,
		Username: "a%b_c",
		Fullname: `x\y`,
		Limit:    20,
		Offset:   40,
	})
	if !strings.Contains(q, "ORDER BY created_at DESC, id DESC") {
		t.Fatalf("order: %s", q)
	}
	if !strings.Contains(q, `username LIKE $`) || !strings.Contains(q, `ESCAPE '\'`) {
		t.Fatalf("username like: %s", q)
	}
	if !strings.Contains(q, `fullname LIKE $`) {
		t.Fatalf("fullname like: %s", q)
	}
	username := pg.LikeContains("a%b_c")
	if args[2] != username {
		t.Fatalf("username arg = %v want %q", args[2], username)
	}
	if args[3] != pg.LikeContains(`x\y`) {
		t.Fatalf("fullname arg = %v want %q", args[3], pg.LikeContains(`x\y`))
	}
	if args[4] != 20 || args[5] != 40 {
		t.Fatalf("limit/offset = %v", args[4:])
	}
	if !strings.Contains(username, `\%`) || !strings.Contains(username, `\_`) {
		t.Fatalf("wildcards not escaped: %q", username)
	}
}
