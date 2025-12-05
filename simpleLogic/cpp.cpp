#include <iostream>
#include <fstream>
#include <sstream>
#include <string>
#include <unordered_map>
#include <vector>
#include <algorithm>
#include <iomanip>

struct Station {
    double min;
    double max;
    double sum;
    long count;
};

int main() {
    std::ios::sync_with_stdio(false);
    std::cin.tie(nullptr);

    std::ifstream file("../data.txt");
    bool isUpperDir = true;

    if (!file.is_open()) {
        file.open("data.txt");
        isUpperDir = false;
        if (!file.is_open()) {
            std::cerr << "Failed to open data file\n";
            return 1;
        }
    }

    std::unordered_map<std::string, Station> stations;
    std::string line;

    while (std::getline(file, line)) {
        size_t delimPos = line.find(';');
        if (delimPos == std::string::npos) continue; // на всякий

        std::string stationName = line.substr(0, delimPos);
        double temperature = std::stod(line.substr(delimPos + 1));

        auto &st = stations[stationName];
        if (st.count == 0) {
            st.min = st.max = st.sum = temperature;
            st.count = 1;
        } else {
            if (temperature < st.min) st.min = temperature;
            if (temperature > st.max) st.max = temperature;
            st.sum += temperature;
            st.count++;
        }
    }

    file.close();

    std::string outputPath = isUpperDir ? "../output.txt" : "output.txt";
    std::ofstream outputFile(outputPath);
    if (!outputFile.is_open()) {
        std::cerr << "Failed to create output file\n";
        return 1;
    }

    std::vector<std::string> keys;
    keys.reserve(stations.size());
    for (auto const& [name, _] : stations) {
        keys.push_back(name);
    }
    std::sort(keys.begin(), keys.end());

    outputFile << "{";
    outputFile << std::fixed << std::setprecision(1);

    bool first = true;
    for (auto const& name : keys) {
        const Station& st = stations.at(name);
        double avg = st.sum / st.count;
        if (!first) outputFile << ", ";
        first = false;
        outputFile << name << "=" << st.min << "/" << avg << "/" << st.max;
    }

    outputFile << "}";
}
