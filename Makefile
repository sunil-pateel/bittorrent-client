test:
	rm coverage.out coverage_by_funcs.txt ; go test -coverprofile coverage.out ; go tool cover -func=coverage.out | awk '{ print $$NF,$$0 }' | sort -nr | cut -f2- -d' ' > ./coverage_by_funcs.txt && rm coverage.out

