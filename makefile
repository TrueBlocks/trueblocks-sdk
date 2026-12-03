all:
	@cd ~/Development/trueblocks-core/build && make sdk
	@cd typescript && make
	@cd python && make

publish:
	@cd typescript && yarn publish
	@cd python && make

update:
	@go get github.com/TrueBlocks/trueblocks-chifra/v6@latest

goMaker:
	@cd ../dev-tools/goMaker && yarn deploy && cd -

# The TypeScript package's version follows the repo's root VERSION file.
generate:
	@make goMaker
	@goMaker
	@cd typescript && npm pkg set version=$$(cat ../../VERSION)

