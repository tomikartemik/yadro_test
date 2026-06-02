.PHONY: test run check check-default check-scenarios check-5-levels

TEST_PACKAGES := $(shell go list -f '{{if or .TestGoFiles .XTestGoFiles}}{{.ImportPath}}{{end}}' ./...)

test:
	@go test $(TEST_PACKAGES)

run:
	@go run ./cmd/dungeon testdata/configs/default.json testdata/scenarios/default.events

check: test check-default check-scenarios check-5-levels

check-default:
	@go run ./cmd/dungeon testdata/configs/default.json testdata/scenarios/default.events > /tmp/impulse-simple-default.out
	@diff -u testdata/scenarios/default.expected.txt /tmp/impulse-simple-default.out

check-scenarios:
	@go run ./cmd/dungeon testdata/configs/default.json testdata/scenarios/success.events > /tmp/impulse-simple-success.out
	@diff -u testdata/scenarios/success.expected.txt /tmp/impulse-simple-success.out
	@go run ./cmd/dungeon testdata/configs/default.json testdata/scenarios/death.events > /tmp/impulse-simple-death.out
	@diff -u testdata/scenarios/death.expected.txt /tmp/impulse-simple-death.out
	@go run ./cmd/dungeon testdata/configs/default.json testdata/scenarios/invalid.events > /tmp/impulse-simple-invalid.out
	@diff -u testdata/scenarios/invalid.expected.txt /tmp/impulse-simple-invalid.out
	@go run ./cmd/dungeon testdata/configs/default.json testdata/scenarios/heal_damage.events > /tmp/impulse-simple-heal-damage.out
	@diff -u testdata/scenarios/heal_damage.expected.txt /tmp/impulse-simple-heal-damage.out
	@go run ./cmd/dungeon testdata/configs/default.json testdata/scenarios/boss_after_close.events > /tmp/impulse-simple-boss-after-close.out
	@diff -u testdata/scenarios/boss_after_close.expected.txt /tmp/impulse-simple-boss-after-close.out

check-5-levels:
	@go run ./cmd/dungeon testdata/configs/5_levels.json testdata/scenarios/5_levels_incomplete.events > /tmp/impulse-simple-5-incomplete.out
	@diff -u testdata/scenarios/5_levels_incomplete.expected.txt /tmp/impulse-simple-5-incomplete.out
	@go run ./cmd/dungeon testdata/configs/5_levels.json testdata/scenarios/5_levels_backtrack_success.events > /tmp/impulse-simple-5-backtrack.out
	@diff -u testdata/scenarios/5_levels_backtrack_success.expected.txt /tmp/impulse-simple-5-backtrack.out
