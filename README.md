# cronnext

cronnext takes a five-field cron expression and prints the next run times, which is handy when you want to check a schedule before pasting it into crontab.

go run . "0,15,30,45 * * * *" --count 5

The output is one RFC3339 timestamp per line. Add --json for an array, and --from 2024-03-01T10:07:00Z to start counting from a fixed point instead of now.

A bad expression, a count outside 1..100, or an unreadable --from value exits with status 1 and a short message on stderr.

go test ./...
