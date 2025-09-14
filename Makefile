m ?= "test"

push:
	git add .
	git commit --allow-empty -m "$(m)"
	git push
