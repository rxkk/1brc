use std::collections::HashMap;
use std::fs::File;
use std::io::{BufRead, BufReader, Write};

struct Station {
    min: f64,
    max: f64,
    sum: f64,
    count: i64,
}

fn main() {
    // read csv ../data.txt
    let file = File::open("../data.txt")
        .or_else(|_| File::open("data.txt"))
        .expect("Failed to open data file");

    let reader = BufReader::new(file);
    let mut stations: HashMap<String, Station> = HashMap::new();

    for line in reader.lines() {
        let line = line.expect("Failed to read line");
        let parts: Vec<&str> = line.split(';').collect();
        
        let station_name = parts[0].to_string();
        let temperature: f64 = parts[1].parse().expect("Failed to parse temperature");

        stations
            .entry(station_name)
            .and_modify(|station| {
                if temperature < station.min {
                    station.min = temperature;
                }
                if temperature > station.max {
                    station.max = temperature;
                }
                station.sum += temperature;
                station.count += 1;
            })
            .or_insert(Station {
                min: temperature,
                max: temperature,
                sum: temperature,
                count: 1,
            });
    }

    // get sorted keys
    let mut keys: Vec<&String> = stations.keys().collect();
    keys.sort();

    // output results to file ../output.txt
    let output_path = if std::path::Path::new("../data.txt").exists() {
        "../output.txt"
    } else {
        "output.txt"
    };

    let mut output_file = File::create(output_path).expect("Failed to create output file");

    // write output. Example: {a=1.0/1.0/1.0, b=1.0/1.5/2.0}
    write!(output_file, "{{").unwrap();

    for (i, station_name) in keys.iter().enumerate() {
        let station = stations.get(*station_name).unwrap();
        let avg = station.sum / station.count as f64;

        if i > 0 {
            write!(output_file, ", ").unwrap();
        }
        write!(output_file, "{}={:.1}/{:.1}/{:.1}", station_name, station.min, avg, station.max).unwrap();
    }

    write!(output_file, "}}").unwrap();
}

