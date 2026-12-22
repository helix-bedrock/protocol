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
	// AchievementStayinFrosty is for swimming in lava with fire resistance.
	AchievementStayinFrosty = 39
	// AchievementMapRoom is for covering a wall with nine fully explored, adjoining maps in frames.
	AchievementMapRoom = 50
	// AchievementFreightStation is for a minecart with hopper moving an item into a chest.
	AchievementFreightStation = 52
	// AchievementSmeltEverything is for a furnace with three hoppers that each touch a chest.
	AchievementSmeltEverything = 53
	// AchievementTasteOfYourOwnMedicine is for poisoning a witch with a splash potion.
	AchievementTasteOfYourOwnMedicine = 54
	// AchievementWhenPigsFly is for riding a pig that takes fall damage.
	AchievementWhenPigsFly = 56
	// AchievementInception is for pushing a piston with a piston, then pulling the first with it.
	AchievementInception = 58
	// AchievementArtificialSelection is for breeding a mule.
	AchievementArtificialSelection = 60
	// AchievementSpawnTheWither is for being near a wither that is built.
	AchievementSpawnTheWither = 62
	// AchievementBeaconator is for being near a beacon whose pyramid reaches its full height.
	AchievementBeaconator = 63
	// AchievementTheEndAgain is for being in the End when the ender dragon is respawned.
	AchievementTheEndAgain = 66
	// AchievementShootingStar is for a firework rocket with a trailing, twinkling star near the player.
	AchievementShootingStar = 68
	// AchievementFashionShow is for posing an armour stand that wears a full set of armour and holds an item.
	AchievementFashionShow = 69
	// AchievementAlternativeFuel is for a furnace burning a dried kelp block.
	AchievementAlternativeFuel = 72
	// AchievementImAMarineBiologist is for taking a fish into a bucket.
	AchievementImAMarineBiologist = 75
	// AchievementMoskstraumen is for being near a conduit that is activated.
	AchievementMoskstraumen = 82
	// AchievementEcholocation is for feeding a dolphin fish so that it leads the player to treasure.
	AchievementEcholocation = 83
	// AchievementWhereHaveYouBeen is for a morning gift from a cat.
	AchievementWhereHaveYouBeen = 84
	// AchievementTopOfTheWorld is for placing scaffolding at the highest block of the world.
	AchievementTopOfTheWorld = 85
	// AchievementSoundTheAlarm is for ringing the bell of a village that is raided.
	AchievementSoundTheAlarm = 87
	// AchievementBuyLowSellHigh is for trading with a villager at a lowered price.
	AchievementBuyLowSellHigh = 88
	// AchievementCoverMeInDebris is for wearing a full set of netherite armour.
	AchievementCoverMeInDebris = 94
	// AchievementFriend is for the regeneration an axolotl gives for killing the mob it fights.
	AchievementFriend = 96
	// AchievementItSpreads is for killing a mob beside a sculk catalyst.
	AchievementItSpreads = 104
	// AchievementBirthdaySong is for an allay dropping a cake at a note block.
	AchievementBirthdaySong = 105
	// AchievementWithOurPowersCombined is for having all three froglights in the inventory.
	AchievementWithOurPowersCombined = 106
	// AchievementCraftersCraftingCrafters is for being near a crafter that crafts a crafter. It is
	// sent in an AwardAchievement packet.
	AchievementCraftersCraftingCrafters = 110
	// AchievementWhoNeedsRockets is for being thrown high by a wind charge. It is sent in an
	// AwardAchievement packet.
	AchievementWhoNeedsRockets = 111
	// AchievementUhOh is for giving TNT to a sulfur cube. It is sent in an AwardAchievement packet.
	AchievementUhOh = 117
	// AchievementWhatGoesAroundComesAround is for killing a frostbite with an ice ball. It is
	// sent in an AwardAchievement packet.
	AchievementWhatGoesAroundComesAround = 127
)
