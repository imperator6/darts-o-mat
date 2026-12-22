package view

import (
	"fmt"
	"io"
	"testing"

	"github.com/sj14/darts-o-mat/internal/server/service"
)

func BenchmarkFriends(b *testing.B) {
	for _, count := range []int{0, 10, 100} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			var list service.FriendList
			for i := range count {
				list.Friends = append(list.Friends, service.Friend{
					AccountID: int64(i + 1), Name: fmt.Sprintf("Player %d", i),
					Username: fmt.Sprintf("user%d", i), Presence: service.PresenceOnline,
				})
			}
			b.ReportAllocs()
			for b.Loop() {
				if err := Friends("bob", list, "", "").Render(b.Context(), io.Discard); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
