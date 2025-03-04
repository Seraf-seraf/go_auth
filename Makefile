# note: call scripts from /scripts
up:
	docker-compose -f ./deployments/docker-compose.yml up -d --build
