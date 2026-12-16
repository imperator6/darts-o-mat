package board

import (
	"time"

	"github.com/sj14/darts-o-mat/internal/common/warning"
	"github.com/skudra-go/ant"
)

// Board is a physical dartboard of an account.
type Board struct {
	ID        int64     `json:"id"`
	AccountID int64     `json:"-"`
	Name      string    `json:"name"`
	CreatedAt time.Time `ant:"default=current_timestamp" json:"created_at"`
	// LastUsedAt is when a game was last started on the board, nil if never.
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
	// Warnings are the problems darts-o-cam last reported about the board, as JSON.
	Warnings warning.List `ant:"-" json:"warnings,omitempty"`
}

// Token lets the board's cameras (darts-o-cam) report darts without a user login.
// Only the SHA-256 hash of the token is stored; a board has at most one.
type Token struct {
	BoardID   int64     `json:"board_id"`
	TokenHash string    `ant:"unique" json:"-"`
	CreatedAt time.Time `ant:"default=current_timestamp" json:"created_at"`
}

func (Token) Configure(b *ant.ModelBuilder[Token]) {
	b.Table("board_tokens")
	b.Key(&ant.Fields[Token]().BoardID).NotGenerated()
}
