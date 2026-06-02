package game

import (
	"fmt"
	"strings"
	"time"

	"impulse/simple/internal/event"
	"impulse/simple/internal/report"
)

func (g *Game) Output() string {
	reports := make([]report.PlayerReport, 0, len(g.players))
	for _, id := range g.order {
		reports = append(reports, g.buildReport(g.players[id]))
	}

	var out strings.Builder
	out.WriteString(strings.Join(g.messages, "\n"))
	if len(g.messages) > 0 {
		out.WriteByte('\n')
	}
	out.WriteString(report.Format(reports))
	return out.String()
}

func (g *Game) buildReport(p *Player) report.PlayerReport {
	state := "FAIL"
	if p.Disqualified {
		state = "DISQUAL"
	} else if p.FloorsCleared == g.monsterFloors() && p.BossKilled {
		state = "SUCCESS"
	}

	leftAt := p.LeftAt
	if p.InDungeon && leftAt == 0 {
		leftAt = g.closeAt
	}

	total := time.Duration(0)
	if p.EnteredAt > 0 && leftAt >= p.EnteredAt {
		total = leftAt - p.EnteredAt
	}

	avgFloor := time.Duration(0)
	if p.FloorsCleared > 0 {
		avgFloor = p.TotalFloorClear / time.Duration(p.FloorsCleared)
	}

	bossTime := time.Duration(0)
	if p.BossKilled {
		bossTime = p.BossElapsed
	}

	return report.PlayerReport{
		State:        state,
		PlayerID:     p.ID,
		TotalTime:    total,
		AvgFloorTime: avgFloor,
		BossTime:     bossTime,
		HP:           p.HP,
	}
}

func (g *Game) impossible(e event.Event, p *Player) {
	g.say(e.At, "Player [%d] makes imposible move [%d]", p.ID, e.ID)
}

func (g *Game) say(at time.Duration, format string, args ...any) {
	g.messages = append(g.messages, fmt.Sprintf("[%s] %s", event.FormatClock(at), fmt.Sprintf(format, args...)))
}
