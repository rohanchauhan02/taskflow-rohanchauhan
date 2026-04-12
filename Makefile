.PHONY: up down restart logs reset test sonar-up sonar-scan mock

# 🚀 Main Commands
up:
	docker compose up -d --build

down:
	docker compose down

restart:
	docker compose down
	docker compose up -d --build

reset:
	docker compose down -v
	docker compose up -d --build

logs:
	docker compose logs -f api

# 🧪 Testing & Quality
test:
	cd backend && go test ./...

mock:
	cd backend && go generate ./...

# 📊 SonarQube
sonar-up:
	docker compose up -d sonarqube sonarqube_db

sonar-scan:
	docker run --rm \
		--network taskflow_default \
		-v "$(PWD):/usr/src" \
		sonarsource/sonar-scanner-cli \
		-Dsonar.projectKey=taskflow-api \
		-Dsonar.sources=. \
		-Dsonar.host.url=http://sonarqube:9000 \
		-Dsonar.login=$(SONAR_TOKEN)
