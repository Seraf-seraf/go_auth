#!/bin/bash
set -e

psql -v ON_ERROR_STOP=1 --username "$DB_USERNAME" <<-EOSQL
  CREATE DATABASE ${DB_DATABASE}_test;
EOSQL
