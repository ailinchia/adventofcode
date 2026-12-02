#!/usr/bin/env python3
import sys

waypoint = 'roygbv'

def calculate_distance(target, current_idx):
    target_idx = waypoint.find(target)

    if target_idx > current_idx:
        distance = target_idx - current_idx
    elif target_idx == current_idx:
        distance = len(waypoint)
    else:
        distance = len(waypoint) - current_idx + target_idx

    return target_idx, distance

def part1(lines):
    for line in lines:
        line = line.strip()

        total_distance = 0
        current_idx = 0

        for c in line:
            current_idx, distance = calculate_distance(c, current_idx)
            total_distance += distance

        print("Total distance:", total_distance)

def get_furthest_waypoint(instructions, current_idx):
    furthest_idx = current_idx

    while True:
        furthest_c = waypoint[furthest_idx]

        if furthest_c in instructions:
            break

        furthest_idx = (furthest_idx - 1) % len(waypoint)

    return furthest_c

def part2(lines):
    for line in lines:
        line = line.strip()

        total_distance = 0
        instructions = {}

        for c in line:
            if c not in instructions:
                instructions[c] = 0

            instructions[c] += 1

        # starts with red waypoint
        current_c = 'r'
        current_idx = waypoint.find(current_c)

        while len(instructions) > 0:
            furthest_c = get_furthest_waypoint(instructions, current_idx)
            current_idx, distance = calculate_distance(furthest_c, current_idx)

            total_distance += distance
            total_distance += (instructions[furthest_c] - 1) * len(waypoint)
            del instructions[furthest_c]

        print("Total distance:", total_distance)

def main():
    lines = sys.stdin.readlines()
    part1(lines)
    part2(lines)

if __name__ == '__main__':
    main()
