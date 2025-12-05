CC = gcc
CFLAGS = -g -Wall -Wextra -O0
SRC = main.c

OBJ = $(SRC:.c=.o)
TARGET = ./a.out


$(TARGET): $(OBJ)
	$(CC) $(CFLAGS) -o $@ $^
