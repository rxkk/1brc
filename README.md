

For generate data test file
```bash
./create_measurements.py 1_000_000_000
```

Of smoller for fast test
```bash
./create_measurements.py 100_000_000
```

Task:
 - for each station calculate min/avg/max temperature
 - sorted by alphabet by station name

Example input:
```
a;1.0
b;1.0
b;2.0
```

Example output:
```
{a=1.0/1.0/1.0, b=1.0/1.5/2.0}
```
