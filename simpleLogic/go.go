package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

type Station struct {
	min   float64
	max   float64
	sum   float64
	count int64
}

func main() {
	// Пытаемся открыть ../data.txt, если не получилось — data.txt
	isUpperDir := true
	file, err := os.Open("../data.txt")
	if err != nil {
		file, err = os.Open("data.txt")
		isUpperDir = false
		if err != nil {
			fmt.Fprintln(os.Stderr, "Failed to open data file")
			os.Exit(1)
		}
	}
	defer file.Close()

	stations := make(map[string]Station)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		// Ищем разделитель ';'
		delimPos := strings.IndexByte(line, ';')
		if delimPos == -1 {
			// строка некорректная, пропускаем
			continue
		}

		stationName := line[:delimPos]
		tempStr := line[delimPos+1:]

		temperature, err := strconv.ParseFloat(tempStr, 64)
		if err != nil {
			// не удалось распарсить число — пропускаем строку
			continue
		}

		station, exists := stations[stationName]
		if !exists {
			// первая запись для станции
			stations[stationName] = Station{
				min:   temperature,
				max:   temperature,
				sum:   temperature,
				count: 1,
			}
		} else {
			// обновляем min/max/sum/count
			if temperature < station.min {
				station.min = temperature
			}
			if temperature > station.max {
				station.max = temperature
			}
			station.sum += temperature
			station.count++
			stations[stationName] = station
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "Error while reading file:", err)
		os.Exit(1)
	}

	// Собираем и сортируем ключи (как в Rust)
	keys := make([]string, 0, len(stations))
	for name := range stations {
		keys = append(keys, name)
	}
	sort.Strings(keys)

	// Определяем путь для output.txt
	filename := "output.txt"
	if isUpperDir {
		filename = "../output.txt"
	}

	outputFile, err := os.Create(filename)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Failed to create output file:", err)
		os.Exit(1)
	}
	defer outputFile.Close()

	writer := bufio.NewWriter(outputFile)
	defer writer.Flush()

	// Пишем результат в формате {a=1.0/1.0/1.0, b=1.0/1.5/2.0}
	_, _ = writer.WriteString("{")

	for i, stationName := range keys {
		station := stations[stationName]
		avg := station.sum / float64(station.count)

		if i > 0 {
			_, _ = writer.WriteString(", ")
		}
		// 1 знак после запятой, как в Rust/C++
		_, _ = fmt.Fprintf(writer, "%s=%.1f/%.1f/%.1f",
			stationName, station.min, avg, station.max)
	}

	_, _ = writer.WriteString("}")
}
