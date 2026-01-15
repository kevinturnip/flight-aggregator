This Project to aggregate airline reservation
- use go @1.24
- using redis as temporary db
- run go mod tidy
- run go run main.go

notes:
- this program run load data from json file at startup and store in redis
- after get the result from API, will be stored in redis for time efficiency and avoid same search at amount of time

I choose this design because its easy to maintain, add new provider.
early i want to use adapter for this program but in the middle i change my mind because its overkill for a simple prgram like this, if it a real world, real http call, it would be nice having concurrency on this.
This program is not perfect, but I tried, I take most time on testing the data, filter, sorting.
Thanks in advance