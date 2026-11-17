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
	if strings.Contains(q, "online =") {
		t.Fatalf("unexpected online filter: %s", q)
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

func TestUserListQuery_OnlineFilter(t *testing.T) {
	online := true
	q, args := userListQuery(domuser.ListFilter{
		Online: &online,
		Limit:  20,
		Offset: 0,
	})
	if !strings.Contains(q, "online = $1") {
		t.Fatalf("online where: %s", q)
	}
	if len(args) != 3 || args[0] != true || args[1] != 20 || args[2] != 0 {
		t.Fatalf("args = %v", args)
	}

	off := false
	q, args = userListQuery(domuser.ListFilter{Online: &off, Limit: 5, Offset: 10})
	if !strings.Contains(q, "online = $1") {
		t.Fatalf("online=false where: %s", q)
	}
	if len(args) != 3 || args[0] != false || args[1] != 5 || args[2] != 10 {
		t.Fatalf("args = %v", args)
	}
}

func TestUserColumns_IncludePresenceFields(t *testing.T) {
	for _, col := range []string{"last_activity_at", "last_login", "last_logout", "online"} {
		if !strings.Contains(userColumns, col) {
			t.Fatalf("missing %s in %q", col, userColumns)
		}
	}
	if !strings.Contains(sqlUserSetPresence, "online = $2") || !strings.Contains(sqlUserSetPresence, "last_activity_at = $3") {
		t.Fatalf("SetPresence sql drifted: %s", sqlUserSetPresence)
	}
	if !strings.Contains(sqlUserTouchLastLogout, "last_logout = $2") {
		t.Fatalf("TouchLastLogout sql drifted: %s", sqlUserTouchLastLogout)
	}
	if !strings.Contains(sqlUserInsert, "$16") {
		t.Fatalf("insert must bind online as $16: %s", sqlUserInsert)
	}
}
