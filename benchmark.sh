#!/bin/bash

# Performance benchmark script for ripcut vs standard cut
# Tests various scenarios and measures execution time

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Build ripcut if not present
if [ ! -f "./build/ripcut" ]; then
    echo -e "${BLUE}Building ripcut...${NC}"
    make build > /dev/null
fi

# Create test data directory
mkdir -p test_data

echo -e "${BLUE}=== RIPCUT vs CUT Performance Benchmark ===${NC}\n"

# Test 1: Small file with simple field extraction
echo -e "${YELLOW}Test 1: Small file (1K lines) - Field extraction${NC}"
echo "Generating test data..."
seq 1 1000 | awk '{print $1 "," $1*2 "," $1*3 "," $1*4 "," $1*5}' > test_data/small.csv

echo "Testing cut..."
time_cut=$(time (cat test_data/small.csv | cut -d, -f 2,4 > /dev/null) 2>&1 | grep real | awk '{print $2}')

echo "Testing ripcut..."
time_ripcut=$(time (cat test_data/small.csv | ./build/ripcut -d, -f 2,4 > /dev/null) 2>&1 | grep real | awk '{print $2}')

echo -e "cut:    ${time_cut}"
echo -e "ripcut: ${time_ripcut}"
echo

# Test 2: Large file with simple field extraction
echo -e "${YELLOW}Test 2: Large file (100K lines) - Field extraction${NC}"
echo "Generating test data..."
seq 1 100000 | awk '{print $1 "," $1*2 "," $1*3 "," $1*4 "," $1*5}' > test_data/large.csv

echo "Testing cut..."
time_cut=$(time (cat test_data/large.csv | cut -d, -f 2,4 > /dev/null) 2>&1 | grep real | awk '{print $2}')

echo "Testing ripcut..."
time_ripcut=$(time (cat test_data/large.csv | ./build/ripcut -d, -f 2,4 > /dev/null) 2>&1 | grep real | awk '{print $2}')

echo -e "cut:    ${time_cut}"
echo -e "ripcut: ${time_ripcut}"
echo

# Test 3: Character extraction
echo -e "${YELLOW}Test 3: Character extraction (50K lines)${NC}"
echo "Generating test data..."
seq 1 50000 | awk '{printf "abcdefghijklmnopqrstuvwxyz%06d\n", $1}' > test_data/chars.txt

echo "Testing cut..."
time_cut=$(time (cat test_data/chars.txt | cut -c 5-15 > /dev/null) 2>&1 | grep real | awk '{print $2}')

echo "Testing ripcut..."
time_ripcut=$(time (cat test_data/chars.txt | ./build/ripcut -c 5-15 > /dev/null) 2>&1 | grep real | awk '{print $2}')

echo -e "cut:    ${time_cut}"
echo -e "ripcut: ${time_ripcut}"
echo

# Test 4: Multi-character delimiter (ripcut only - cut doesn't support this)
echo -e "${YELLOW}Test 4: Multi-character delimiter (ripcut only feature)${NC}"
echo "Generating test data..."
seq 1 50000 | awk '{print $1 "::" $1*2 "::" $1*3 "::" $1*4}' > test_data/multi_delim.txt

echo "Testing ripcut with multi-char delimiter..."
time_ripcut=$(time (cat test_data/multi_delim.txt | ./build/ripcut -d "::" -f 1,3 > /dev/null) 2>&1 | grep real | awk '{print $2}')

echo -e "ripcut: ${time_ripcut} ${GREEN}(cut doesn't support multi-char delimiters)${NC}"
echo

# Test 5: Field reordering (ripcut enhancement)
echo -e "${YELLOW}Test 5: Field reordering (ripcut enhancement)${NC}"
echo "Using existing large.csv..."

echo "Testing standard cut (fields in original order)..."
time_cut=$(time (cat test_data/large.csv | cut -d, -f 1,3,5 > /dev/null) 2>&1 | grep real | awk '{print $2}')

echo "Testing ripcut with field reordering..."
time_ripcut=$(time (cat test_data/large.csv | ./build/ripcut -d, -f 5,1,3 > /dev/null) 2>&1 | grep real | awk '{print $2}')

echo -e "cut:    ${time_cut} ${YELLOW}(no reordering)${NC}"
echo -e "ripcut: ${time_ripcut} ${GREEN}(with reordering 5,1,3)${NC}"
echo

# Test 6: Byte extraction on binary-like data
echo -e "${YELLOW}Test 6: Byte extraction (30K lines)${NC}"
echo "Generating binary-like test data..."
seq 1 30000 | awk '{printf "%c%c%c%c%c%c%c%c%06d\n", 65+($1%26), 66+($1%25), 67+($1%24), 68+($1%23), 69+($1%22), 70+($1%21), 71+($1%20), 72+($1%19), $1}' > test_data/binary.dat

echo "Testing cut..."
time_cut=$(time (cat test_data/binary.dat | cut -b 3-8 > /dev/null) 2>&1 | grep real | awk '{print $2}')

echo "Testing ripcut..."
time_ripcut=$(time (cat test_data/binary.dat | ./build/ripcut -b 3-8 > /dev/null) 2>&1 | grep real | awk '{print $2}')

echo -e "cut:    ${time_cut}"
echo -e "ripcut: ${time_ripcut}"
echo

# Test 7: Wide fields (many columns)
echo -e "${YELLOW}Test 7: Wide data (20 fields, 20K lines)${NC}"
echo "Generating wide test data..."
seq 1 20000 | awk '{printf "%d", $1; for(i=2; i<=20; i++) printf ",%d", $1*i; printf "\n"}' > test_data/wide.csv

echo "Testing cut..."
time_cut=$(time (cat test_data/wide.csv | cut -d, -f 2,5,8,12,18 > /dev/null) 2>&1 | grep real | awk '{print $2}')

echo "Testing ripcut..."
time_ripcut=$(time (cat test_data/wide.csv | ./build/ripcut -d, -f 2,5,8,12,18 > /dev/null) 2>&1 | grep real | awk '{print $2}')

echo -e "cut:    ${time_cut}"
echo -e "ripcut: ${time_ripcut}"
echo

# Test 8: Memory usage comparison using time -v (if available)
echo -e "${YELLOW}Test 8: Memory usage comparison${NC}"
if command -v /usr/bin/time >/dev/null 2>&1; then
    echo "Testing memory usage with large file..."
    
    echo "cut memory usage:"
    /usr/bin/time -v sh -c "cat test_data/large.csv | cut -d, -f 2,4 > /dev/null" 2>&1 | grep "Maximum resident set size" || echo "Memory stats not available on this system"
    
    echo "ripcut memory usage:"
    /usr/bin/time -v sh -c "cat test_data/large.csv | ./build/ripcut -d, -f 2,4 > /dev/null" 2>&1 | grep "Maximum resident set size" || echo "Memory stats not available on this system"
else
    echo "GNU time not available, skipping memory test"
fi

echo
echo -e "${BLUE}=== Benchmark Complete ===${NC}"
echo -e "${GREEN}Key ripcut advantages:${NC}"
echo

# Cleanup option
read -p "Remove test data? (y/N): " cleanup
if [[ $cleanup =~ ^[Yy]$ ]]; then
    rm -rf test_data
    echo "Test data removed."
fi