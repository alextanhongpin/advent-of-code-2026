# /// script
# requires-python = ">=3.12"
# dependencies = [
#     "z3>=0.2.0",
#     "z3-solver>=5.5.0.0",
# ]
# ///
import collections as cl
import functools as ft
import itertools as it
import sys

import z3

IN = sys.stdin.read()

# SPN is +188,+42 from WJH
# WBTGWT is at 14035,13568
# JMHT is between SQD and TN

s = z3.Solver()

variables = {}


def mk_vars(S):
    if S not in variables:
        variables[S] = (z3.Real(f"{S}_x"), z3.Real(f"{S}_y"))


for ln in IN.strip().split("\n"):
    print(ln)
    words = ln.split(" ")
    if len(words) == 4:
        assert words[1] == "is"
        assert words[2] == "at"

        S = words[0]
        pos_x, pos_y = map(int, words[3].split(","))

        mk_vars(S)
        print(S, "=", pos_x, pos_y)
        s.add(variables[S][0] == pos_x)
        s.add(variables[S][1] == pos_y)

    elif len(words) == 5:
        assert words[1] == "is"
        assert words[3] == "from"

        S0 = words[0]
        S1 = words[4]
        delta_x, delta_y = map(int, words[2].split(","))

        mk_vars(S0)
        mk_vars(S1)

        print(S0, "=", S1, "plus", delta_x, delta_y)

        s.add(variables[S1][0] + delta_x == variables[S0][0])
        s.add(variables[S1][1] + delta_y == variables[S0][1])
    elif len(words) == 6:
        assert words[1] == "is"
        assert words[2] == "between"
        assert words[4] == "and"

        S0 = words[0]
        SA = words[3]
        SB = words[5]

        print(S0, "=", "midpoint", SA, SB)

        mk_vars(S0)
        mk_vars(SA)
        mk_vars(SB)
        s.add(variables[SA][0] + variables[SB][0] == 2 * variables[S0][0])
        s.add(variables[SA][1] + variables[SB][1] == 2 * variables[S0][1])
    else:
        assert False

assert s.check() == z3.sat

m = s.model()
print(m[variables["SHOVEL"][0]])
print(m[variables["SHOVEL"][1]])

print(m[variables["X"][0]])
print(m[variables["X"][1]])

points = []
for _, (varx, vary) in variables.items():
    points.append((m[varx], m[vary]))
points = set(points)

for x, y in points:
    if (
        (x + 1, y + 1) in points
        and (x + 1, y - 1) in points
        and (x - 1, y + 1) in points
        and (x - 1, y - 1) in points
    ):
        print(x, y)
