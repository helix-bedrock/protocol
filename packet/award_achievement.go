package packet

import (
	"github.com/helix-bedrock/protocol"
)

// AwardAchievement is sent by the server to award an achievement to a player.
type AwardAchievement struct {
	// AchievementID is the ID of the achievement that should be awarded to the player, one of the
	// protocol.Achievement constants. The client takes only 110, 111, 117 and 127 from this packet and
	// ignores any other: those go in an Event packet with a protocol.AchievementAwardedEvent.
	AchievementID int32
}

// ID returns the packet's ID.
func (*AwardAchievement) ID() uint32 {
	return IDAwardAchievement
}

func (pk *AwardAchievement) Marshal(io protocol.IO) {
	io.Int32(&pk.AchievementID)
}
