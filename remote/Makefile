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

# color definitions
ifeq ($(NO_COLOR),1)
	B :=
	L :=
	R :=
	GREEN :=
	RED :=
	YELLOW :=
	BLUE :=
else
	B := $(shell tput bold 2>/dev/null || true)
	L := $(shell tput dim 2>/dev/null || true)
	R := $(shell tput sgr0 2>/dev/null || true)
	GREEN := $(shell tput setaf 2 2>/dev/null || true)
	RED := $(shell tput setaf 1 2>/dev/null || true)
	YELLOW := $(shell tput setaf 3 2>/dev/null || true)
	BLUE := $(shell tput setaf 4 2>/dev/null || true)
endif

.PHONY: all help start stop restart install rebuild ps logs status apache-install apache-test perms

all: help

help:
	@printf "${B}${GREEN}RNDG Cosmic Entropy Server${R}\n\n"
	@printf "  ${B}%-16s${R} %s\n" "help"           "show this help"
	@printf "  ${B}%-16s${R} %s\n" "start"          "start container"
	@printf "  ${B}%-16s${R} %s\n" "stop"           "stop container"
	@printf "  ${B}%-16s${R} %s\n" "restart"        "restart containers"
	@printf "  ${B}%-16s${R} %s\n" "install"        "apply perms, install Apache vhost and rebuild everything"
	@printf "  ${B}%-16s${R} %s\n" "rebuild"        "apply perms and rebuild containers only"
	@printf "  ${B}%-16s${R} %s\n" "ps"             "show container status"
	@printf "  ${B}%-16s${R} %s\n" "logs"           "follow the logs"
	@printf "  ${B}%-16s${R} %s\n" "status"         "check 2G file, port, smoke test and recent log"
	@printf "  ${B}%-16s${R} %s\n" "apache-install" "copy vhost config and reload Apache"
	@printf "  ${B}%-16s${R} %s\n" "apache-test"    "validate Apache config"
	@printf "  ${B}%-16s${R} %s\n" "perms"          "normalize files ownership and permissions"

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