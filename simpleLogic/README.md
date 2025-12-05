
Simple logic: 
 - read by line
 - collect info in memory hash-map (key is station name) for each station: min / sum / max / count
 - on the end - sort hash-map by station name -> formate string -> write it to file in one operation

Goal:
 - readable code
 - similar logic in different languages
 - compare performance by languages

# PHP
```bash
/usr/bin/time -v php php.php
```
User time (seconds): 97.00
System time (seconds): 0.29
Percent of CPU this job got: 99%
Elapsed (wall clock) time (h:mm:ss or m:ss): 1:37.34
Maximum resident set size (kbytes): 40948


# GoLang

```bash
# build
go build go.go

# run
/usr/bin/time -v ./go

# clear 
rm ./go
```
User time (seconds): 11.07
System time (seconds): 0.90
Percent of CPU this job got: 101%
Elapsed (wall clock) time (h:mm:ss or m:ss): 0:11.85
Maximum resident set size (kbytes): 3160900


# Rust
```bash
# build
rustc -O rust.rs -o rust

# run
/usr/bin/time -v ./rust

# clear
rm ./rust
```
Command being timed: "./rust"
User time (seconds): 10.04
System time (seconds): 0.26
Percent of CPU this job got: 99%
Elapsed (wall clock) time (h:mm:ss or m:ss): 0:10.30
Maximum resident set size (kbytes): 3388


# C++
```bash
# build
g++ -O3 -o cpp cpp.cpp

# run
/usr/bin/time -v ./cpp

# clear
rm ./cpp
```
User time (seconds): 9.30
System time (seconds): 0.19
Percent of CPU this job got: 99%
Elapsed (wall clock) time (h:mm:ss or m:ss): 0:09.50
Maximum resident set size (kbytes): 4888
