package domain

type playerstat int

type Statistics struct {
	TotalTreasureCollected int `json:"total_treasure_collected"`
	DeepestLevelReached    int `json:"deepest_level_reached"`
	DefeatedEnemies        int `json:"defeated_enemies"`
	FoodConsumed           int `json:"food_consumed"`
	ElixirsDrunk           int `json:"elixirs_drunk"`
	ScrollsRead            int `json:"scrolls_read"`
	TotalHitsDealt         int `json:"total_hits_dealt"`
	TotalHitsReceived      int `json:"total_hits_received"`
	TilesTraveled          int `json:"tiles_traveled"`
}

func (p *playerstat) Increase() {
	*p++
}
