# Dungeon challenge

Straightforward implementation of the dungeon challenge processor.

## Approach

This is the standard and practical solution for the task.
The program is built around an explicit player state machine: every incoming event updates the current player state, writes output events when needed, and the final report is calculated from the accumulated state.

The code keeps one `Player` state per player and applies incoming events one by one.
Parsing, event processing, and final report formatting are split into separate packages.

An alternative version of the same task implemented through a transition graph is available here:
https://github.com/tomikartemik/yadro_test_graph.git

## Project structure

```text
cmd/dungeon/              CLI entry point
internal/config/          config loading
internal/event/           event parsing and time formatting
internal/game/            player state machine and game rules
internal/report/          final report formatting
testdata/configs/         sample configs for checks
testdata/scenarios/       input events and expected outputs
Makefile                  run and verification commands
```

The main rules are implemented in `internal/game`.
The package keeps player state, validates incoming events, tracks floor progress, and builds the final report.

## Usage

Run:

```bash
make run
```

or directly:

```bash
go run ./cmd/dungeon
```

By default the app reads `testdata/configs/default.json` and `testdata/scenarios/default.events`.
You can pass custom files as two optional arguments:

```bash
go run ./cmd/dungeon path/to/config.json path/to/events
```

Additional scenarios:

```bash
go run ./cmd/dungeon testdata/configs/default.json testdata/scenarios/default.events
go run ./cmd/dungeon testdata/configs/default.json testdata/scenarios/success.events
go run ./cmd/dungeon testdata/configs/default.json testdata/scenarios/death.events
go run ./cmd/dungeon testdata/configs/default.json testdata/scenarios/invalid.events
go run ./cmd/dungeon testdata/configs/default.json testdata/scenarios/heal_damage.events
go run ./cmd/dungeon testdata/configs/default.json testdata/scenarios/boss_after_close.events
go run ./cmd/dungeon testdata/configs/5_levels.json testdata/scenarios/5_levels_incomplete.events
go run ./cmd/dungeon testdata/configs/5_levels.json testdata/scenarios/5_levels_backtrack_success.events
```

Compare a scenario with expected output:

```bash
go run ./cmd/dungeon testdata/configs/default.json testdata/scenarios/success.events > /tmp/success.out
diff -u testdata/scenarios/success.expected.txt /tmp/success.out
```

Test:

```bash
make test
```

Full local check, including expected output comparison:

```bash
make check
```

Specific checks:

```bash
make check-default
make check-scenarios
make check-5-levels
```

## Test data

Configs:

- `testdata/configs/default.json`: task example config.
- `testdata/configs/5_levels.json`: larger dungeon with 5 floors and 5 monsters per monster floor.

Scenarios:

- `default.events`: original task example.
- `success.events`: one successful run through monsters and boss.
- `death.events`: player dies after receiving damage.
- `invalid.events`: unregistered player and impossible moves.
- `heal_damage.events`: health restoration, damage, and HP cap.
- `boss_after_close.events`: boss kill after dungeon close is not counted.
- `5_levels_incomplete.events`: player cannot move forward or kill boss before clearing monsters.
- `5_levels_backtrack_success.events`: player leaves a partially cleared floor, returns, keeps progress, clears all floors, and kills the boss.

Each `.events` file has a matching `.expected.txt` file in the same directory.

## Notes

Assumption from the provided example: `Floors` includes the boss floor, so only `Floors - 1` floors contain monsters and are included in average floor clear time.
