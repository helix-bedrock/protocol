package protocol

// The IDs of the achievements a server awards. The client detects most achievements by itself;
// these are the ones it cannot see, which the server names in an Event packet
// (AchievementAwardedEvent) or, for the newest, in an AwardAchievement packet. The client makes
// the award, and only in a world whose StartGame leaves achievements on.
const (
	// AchievementReturnToSender is for killing a ghast with its own fireball.
	AchievementReturnToSender = 37
	// AchievementSniperDuel is for killing a skeleton with an arrow from at least 50 blocks away.
	AchievementSniperDuel = 38
	// AchievementTopOfTheWorld is for placing scaffolding at the highest block of the world.
	AchievementTopOfTheWorld = 85
	// AchievementCraftersCraftingCrafters is for being near a crafter that crafts a crafter. It is
	// sent in an AwardAchievement packet.
	AchievementCraftersCraftingCrafters = 110
	// AchievementWhoNeedsRockets is for being thrown high by a wind charge. It is sent in an
	// AwardAchievement packet.
	AchievementWhoNeedsRockets = 111
	// AchievementWhatGoesAroundComesAround is for killing a breeze with a wind charge. It is sent
	// in an AwardAchievement packet.
	AchievementWhatGoesAroundComesAround = 127
)
