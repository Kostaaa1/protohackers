RUN_ARGS := $(wordlist 2,$(words $(MAKECMDGOALS)),$(MAKECMDGOALS))

$(eval $(RUN_ARGS):;@:)

.PHONY: run

run:
	@go run ./$(RUN_ARGS) & \
	PID=$$!; \
	sleep 3; \
	bore local 60023 --to 159.223.110.159; \
	EXIT_CODE=$$?; \
	kill $$PID 2>/dev/null; \
	exit $$EXIT_CODE