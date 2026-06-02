package game

import (
	"time"

	"impulse/simple/internal/config"
	"impulse/simple/internal/event"
)

func New(cfg config.Config) (*Game, error) {
	openAt, err := event.ParseClock(cfg.OpenAt)
	if err != nil {
		return nil, err
	}

	return &Game{
		cfg:     cfg,
		openAt:  openAt,
		closeAt: openAt + time.Duration(cfg.Duration)*time.Hour,
		players: make(map[int]*Player),
	}, nil
}

func Run(cfg config.Config, events []event.Event) (string, error) {
	g, err := New(cfg)
	if err != nil {
		return "", err
	}

	for _, e := range events {
		g.Apply(e)
	}

	return g.Output(), nil
}

func (g *Game) Apply(e event.Event) {
	p := g.player(e.PlayerID)

	if p.Done {
		return
	}

	if e.ID != event.Register && !p.Registered {
		p.Disqualified = true
		p.Done = true
		g.say(e.At, "Player [%d] is disqualified", p.ID)
		return
	}

	if p.InDungeon && e.At >= g.closeAt {
		p.InDungeon = false
		p.Done = true
		p.LeftAt = g.closeAt
		return
	}

	switch e.ID {
	case event.Register:
		p.Registered = true
		g.say(e.At, "Player [%d] registered", p.ID)
	case event.EnterDungeon:
		if p.InDungeon || e.At < g.openAt || e.At >= g.closeAt {
			g.impossible(e, p)
			return
		}
		p.InDungeon = true
		p.Floor = 1
		p.EnteredAt = e.At
		p.FloorStartedAt = e.At
		p.FloorKills = make([]int, g.monsterFloors()+1)
		p.FloorCleared = make([]bool, g.monsterFloors()+1)
		p.FloorElapsed = make([]time.Duration, g.monsterFloors()+1)
		g.enterFloor(p, e.At)
		g.say(e.At, "Player [%d] entered the dungeon", p.ID)
	case event.KillMonster:
		if !p.InDungeon || p.Floor < 1 || p.Floor > g.monsterFloors() || p.FloorKills[p.Floor] >= g.cfg.Monsters {
			g.impossible(e, p)
			return
		}
		p.FloorKills[p.Floor]++
		p.MonstersKilled = p.FloorKills[p.Floor]
		g.say(e.At, "Player [%d] killed the monster", p.ID)
		if p.FloorKills[p.Floor] == g.cfg.Monsters {
			g.clearFloor(p, e.At)
		}
	case event.NextFloor:
		if !p.InDungeon || p.Floor >= g.cfg.Floors || !g.floorIsClear(p) {
			g.impossible(e, p)
			return
		}
		g.leaveFloor(p, e.At)
		p.Floor++
		if p.Floor <= g.monsterFloors() {
			p.MonstersKilled = p.FloorKills[p.Floor]
		} else {
			p.MonstersKilled = 0
		}
		p.FloorStartedAt = e.At
		g.enterFloor(p, e.At)
		g.say(e.At, "Player [%d] went to the next floor", p.ID)
	case event.PreviousFloor:
		if !p.InDungeon || p.Floor <= 1 {
			g.impossible(e, p)
			return
		}
		g.leaveBoss(p, e.At)
		g.leaveFloor(p, e.At)
		p.Floor--
		if p.Floor <= g.monsterFloors() {
			p.MonstersKilled = p.FloorKills[p.Floor]
		} else {
			p.MonstersKilled = 0
		}
		g.enterFloor(p, e.At)
		g.say(e.At, "Player [%d] went to the previous floor", p.ID)
	case event.EnterBossFloor:
		if !p.InDungeon || p.Floor != g.cfg.Floors || p.FloorsCleared < g.monsterFloors() || p.BossKilled || p.OnBoss {
			g.impossible(e, p)
			return
		}
		g.enterBoss(p, e.At)
		g.say(e.At, "Player [%d] entered the boss's floor", p.ID)
	case event.KillBoss:
		if !p.InDungeon || !p.OnBoss || p.BossKilled {
			g.impossible(e, p)
			return
		}
		p.BossKilled = true
		p.BossKilledAt = e.At
		g.leaveBoss(p, e.At)
		g.say(e.At, "Player [%d] killed the boss", p.ID)
	case event.LeaveDungeon:
		if !p.InDungeon {
			g.impossible(e, p)
			return
		}
		p.InDungeon = false
		p.Done = true
		p.LeftAt = e.At
		g.say(e.At, "Player [%d] left the dungeon", p.ID)
	case event.CannotContinue:
		p.Disqualified = true
		p.Done = true
		if p.InDungeon {
			p.InDungeon = false
			p.LeftAt = e.At
		}
		g.say(e.At, "Player [%d] cannot continue due to [%s]", p.ID, e.Extra)
	case event.Heal:
		if !p.InDungeon {
			g.impossible(e, p)
			return
		}
		p.HP += e.ExtraInt
		if p.HP > 100 {
			p.HP = 100
		}
		g.say(e.At, "Player [%d] has restored [%d] of health", p.ID, e.ExtraInt)
	case event.TakeDamage:
		if !p.InDungeon {
			g.impossible(e, p)
			return
		}
		p.HP -= e.ExtraInt
		if p.HP < 0 {
			p.HP = 0
		}
		g.say(e.At, "Player [%d] recieved [%d] of damage", p.ID, e.ExtraInt)
		if p.HP == 0 {
			p.Dead = true
			p.Done = true
			p.InDungeon = false
			p.LeftAt = e.At
			g.say(e.At, "Player [%d] is dead", p.ID)
		}
	default:
		g.impossible(e, p)
	}
}
