.PHONY: docs

docs:
	find docs \( -name "*.html" -o -name "*.br" \) -delete
	echo "notes.eatonphil.com" > docs/CNAME
	python3 -m venv .env
	.env/bin/pip install mistune==0.8.4 feedgen pygments==2.15.1
	.env/bin/python ./scripts/build.py
