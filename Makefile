# Every check that CI's "check" job runs, plus the secret scan, on this computer.
# On a clean tree a pass leaves a receipt for the commit, which `abcd land` reads.
.PHONY: preflight
preflight:
	@bash .github/tests/preflight.sh
