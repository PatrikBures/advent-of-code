#!/usr/bin/env bash

make
valgrind --log-file=valgrind.log --tool=memcheck --leak-check=full --show-leak-kinds=all --track-origins=yes ./a.out
