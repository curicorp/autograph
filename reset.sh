#!/bin/bash

docker system prune -f

goose --dir src/back-end/src/database/migrations sqlite3 ./src/back-end/src/sqlite/database.db reset
./up.sh

sudo rm -rf /tmp/*
