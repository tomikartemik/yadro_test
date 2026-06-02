package game

import (
	"time"

	"impulse/simple/internal/config"
)

type Game struct {
	cfg      config.Config
	openAt   time.Duration
	closeAt  time.Duration
	players  map[int]*Player
	order    []int
	messages []string
}

type Player struct {
	ID              int
	Registered      bool
	InDungeon       bool
	Done            bool
	Dead            bool
	Disqualified    bool
	HP              int
	Floor           int
	MonstersKilled  int
	FloorsCleared   int
	EnteredAt       time.Duration
	LeftAt          time.Duration
	FloorStartedAt  time.Duration
	FloorKills      []int
	FloorCleared    []bool
	FloorElapsed    []time.Duration
	FloorEnteredAt  time.Duration
	TotalFloorClear time.Duration
	BossEnteredAt   time.Duration
	BossElapsed     time.Duration
	BossKilledAt    time.Duration
	BossKilled      bool
	OnBoss          bool
}

func (g *Game) player(id int) *Player {
	if p, ok := g.players[id]; ok {
		return p
	}

	p := &Player{ID: id, HP: 100}
	g.players[id] = p
	g.order = append(g.order, id)
	return p
}

func (g *Game) monsterFloors() int {
	if g.cfg.Floors <= 1 {
		return 0
	}
	return g.cfg.Floors - 1
}

func (g *Game) floorIsClear(p *Player) bool {
	if p.Floor > g.monsterFloors() {
		return true
	}
	return p.FloorCleared[p.Floor]
}

func (g *Game) enterFloor(p *Player, at time.Duration) {
	if p.Floor <= g.monsterFloors() && !p.FloorCleared[p.Floor] {
		p.FloorEnteredAt = at
	}
}

func (g *Game) leaveFloor(p *Player, at time.Duration) {
	if p.Floor > g.monsterFloors() || p.FloorCleared[p.Floor] || p.FloorEnteredAt == 0 {
		return
	}

	p.FloorElapsed[p.Floor] += at - p.FloorEnteredAt
	p.FloorEnteredAt = 0
}

func (g *Game) clearFloor(p *Player, at time.Duration) {
	if p.FloorCleared[p.Floor] {
		return
	}

	if p.FloorEnteredAt != 0 {
		p.FloorElapsed[p.Floor] += at - p.FloorEnteredAt
		p.FloorEnteredAt = 0
	}

	p.FloorCleared[p.Floor] = true
	p.FloorsCleared++
	p.TotalFloorClear += p.FloorElapsed[p.Floor]
}

func (g *Game) enterBoss(p *Player, at time.Duration) {
	p.OnBoss = true
	p.BossEnteredAt = at
}

func (g *Game) leaveBoss(p *Player, at time.Duration) {
	if !p.OnBoss || p.BossEnteredAt == 0 {
		p.OnBoss = false
		return
	}

	p.BossElapsed += at - p.BossEnteredAt
	p.BossEnteredAt = 0
	p.OnBoss = false
}
