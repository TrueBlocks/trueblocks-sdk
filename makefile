all:
	@cd ~/Development/trueblocks-core/build && make sdk

update:
	@go get github.com/TrueBlocks/trueblocks-chifra/v6@latest

goMaker:
	@make -C ../build goMaker

generate:
	@../bin/goMaker

