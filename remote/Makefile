# SERVER Makefile
# @author Fred Brooker <git@gscloud.cz>

-include .env
export REMOTE_USER REMOTE_GROUP DIR_MODE FILE_MODE NOISE_MODE RNDG_PORT

REMOTE_USER  ?= www-data
REMOTE_GROUP ?= www-data
DIR_MODE     ?= 0755
FILE_MODE    ?= 0644
NOISE_MODE   ?= 0444
RNDG_PORT    ?= 9100

COMPOSE    := docker compose
APACHE_SRC := rndg.hmcgames.com.conf
APACHE_DST := /etc/apache2/sites-available/rndg.hmcgames.com.conf

.PHONY: help start stop restart install rebuild ps logs status apache-install apache-test perms

help:
	@printf "RNDG Remote Control\n\nTargets:\n"
	@printf "  start          Start containers\n"
	@printf "  stop           Stop containers\n"
	@printf "  restart        Restart containers\n"
	@printf "  install        Apply perms, install Apache vhost and rebuild\n"
	@printf "  rebuild        Apply perms and rebuild containers only\n"
	@printf "  ps             Show container status\n"
	@printf "  logs           Follow container logs\n"
	@printf "  status         Check 2G file, port, smoke test and recent log\n"
	@printf "  apache-install Copy vhost config and reload Apache\n"
	@printf "  apache-test    Validate Apache config\n"
	@printf "  perms          Normalize ownership and permissions\n"

start:
	$(COMPOSE) up -d

stop:
	$(COMPOSE) down

restart:
	$(COMPOSE) restart

rebuild: perms
	$(COMPOSE) up -d --build --remove-orphans

install: perms apache-install rebuild

ps:
	$(COMPOSE) ps

logs:
	$(COMPOSE) logs -f --tail=100

status:
	@ls -lh 2G
	@$(COMPOSE) ps
	@curl -sfI http://127.0.0.1:$(RNDG_PORT)/s0 | head -n 5
	@printf "\n\n"
	@tail -n 10 /var/log/apache2/rndg.hmcgames.com.access.log

apache-test:
	apache2ctl configtest

apache-install:
	@test -f "$(APACHE_SRC)" || { echo "Missing $(APACHE_SRC)"; exit 1; }
	install -m 0644 "$(APACHE_SRC)" "$(APACHE_DST)"
	a2ensite rndg.hmcgames.com.conf >/dev/null 2>&1 || true
	apache2ctl configtest
	systemctl reload apache2

perms:
	@UID_NUM=$$(id -u "$(REMOTE_USER)"); \
	GID_NUM=$$(getent group "$(REMOTE_GROUP)" | cut -d: -f3); \
	test -n "$$UID_NUM" && test -n "$$GID_NUM" || { echo "Invalid user/group"; exit 1; }; \
	chown -R "$$UID_NUM:$$GID_NUM" .
	@find . -type d -exec chmod "$(DIR_MODE)" {} +
	@find . -type f ! -name '2G' ! -name '.env' -exec chmod "$(FILE_MODE)" {} +
	@if [ -f .env ]; then chmod 0640 .env; fi
	@if [ -f 2G ]; then chmod "$(NOISE_MODE)" 2G; fi