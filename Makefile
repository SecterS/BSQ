all: bsq
bsq: $(wildcard *.go) go.mod
	go build -o bsq .
clean:
	rm -f bsq
fclean: clean
re:
	$(MAKE) fclean
	$(MAKE) all
.PHONY: all clean fclean re