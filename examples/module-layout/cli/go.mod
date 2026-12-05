module example.com/gom-cli

go 1.27

require (
	example.com/gom-textkit v0.0.0
	github.com/podhmo/gom v0.0.0
)

replace github.com/podhmo/gom => ../../..

replace example.com/gom-textkit => ../textkit
