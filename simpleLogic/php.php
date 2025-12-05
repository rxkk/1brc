<?php

//- read csv by line
$file = fopen('../data.txt', 'r');
$stations = [];
while (($line = fgetcsv($file, null, ';')) !== false) {
    $stationName = $line[0];
    $temperature = floatval($line[1]);

    if (!isset($stations[$stationName])) {
        $stations[$stationName] = [
            'min' => $temperature,
            'max' => $temperature,
            'sum' => $temperature,
            'count' => 1,
        ];
    } else {
        $stations[$stationName]['min'] = min($stations[$stationName]['min'], $temperature);
        $stations[$stationName]['max'] = max($stations[$stationName]['max'], $temperature);
        $stations[$stationName]['sum'] += $temperature;
        $stations[$stationName]['count'] += 1;
    }
}

fclose($file);

//- sort hash-map
ksort($stations);

//- write output. Example: {a=1.0/1.0/1.0, b=1.0/1.5/2.0}
$outputFile = fopen('../output.txt', 'w');
fwrite($outputFile, '{');
foreach ($stations as $stationName => $data) {
    $average = round($data['sum'] / $data['count'], 1);
    fwrite($outputFile, "$stationName={$data['min']}/{$average}/{$data['max']}, ");
}

// remove last comma and space
fseek($outputFile, -2, SEEK_END);

// close
fwrite($outputFile, '}');
fclose($outputFile);
