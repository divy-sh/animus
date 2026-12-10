/*
Package animus provides an in-memory database (similar to Redis) implemented in Go.

Animus supports various data types like strings, hashes, and lists, along with features
such as expiration handling (TTL, LRU), and basic commands.

Key Features:
  - **ARCOUNT (Array)**: ARCOUNT [KEY]
    Returns the number...
  - **ARDEL (Array)**: ARDEL [KEY] [INDEX]
    Deletes an element.
  - **ARDELRANGE (Array)**: ARDELRANGE [KEY] [START] [END]
    Deletes a range.
  - **ARGET (Array)**: ARGET [KEY] [INDEX]
    Gets an element.
  - **ARGETRANGE (Array)**: ARGETRANGE [KEY] [START] [END]
    Gets a range.
  - **ARGREP (Array)**: ARGREP [KEY] [PATTERN]
    Gets matching elements.
  - **COPY (String)**: COPY
  - **DEL (String)**: DEL
  - **EXISTS (String)**: EXISTS
  - **EXPIRE (String)**: EXPIRE
  - **EXPIREAT (String)**: EXPIREAT
  - **EXPIRETIME (String)**: EXPIRETIME
  - **KEYS (String)**: KEYS
  - **HSET (Hash)**: HSET
  - **HGET (Hash)**: HGET
  - **HEXISTS (Hash)**: HEXISTS
  - **HEXPIRE (Hash)**: HEXPIRE
  - **HDEL (Hash)**: HDEL
  - **HGETALL (Hash)**: HGETALL
  - **BLMOVE (List)**: BLMOVE
  - **LINDEX (List)**: LINDEX
  - **LINSERT (List)**: LINSERT
  - **LLEN (List)**: LLEN
  - **LMOVE (List)**: LMOVE
  - **LRANGE (List)**: LRANGE
  - **LPOP (List)**: LPOP
  - **LPUSH (List)**: LPUSH
  - **RPOP (List)**: RPOP
  - **RPUSH (List)**: RPUSH
  - **PING (String)**: PING
  - **COMMAND (String)**: COMMAND
  - **CONFIG (String)**: CONFIG
  - **INFO (String)**: INFO
  - **HELP (Help)**: HELP
  - **SADD (Set)**: SADD
  - **SCARD (Set)**: SCARD
  - **SDIFF (Set)**: SDIFF
  - **SDIFFSTORE (Set)**: SDIFFSTORE
  - **SISMEMBER (Set)**: SISMEMBER
  - **APPEND (String)**: APPEND
  - **DECR (String)**: DECR
  - **DECRBY (String)**: DECRBY
  - **DELEX (String)**: DELEX
  - **GET (String)**: GET
  - **GETDEL (String)**: GETDEL
  - **GETEX (String)**: GETEX
  - **GETRANGE (String)**: GETRANGE
  - **SUBSTR (Set)**: SUBSTR
  - **GETSET (String)**: GETSET
  - **INCR (String)**: INCR
  - **INCRBY (String)**: INCRBY
  - **INCRBYFLOAT (String)**: INCRBYFLOAT
  - **LCS (List)**: LCS
  - **MGET (String)**: MGET
  - **MSET (String)**: MSET
  - **MSETNX (String)**: MSETNX
  - **PSETEX (String)**: PSETEX
  - **SET (String)**: SET
  - **SETEX (String)**: SETEX
  - **SETNX (String)**: SETNX
  - **SETRANGE (String)**: SETRANGE
  - **STRLEN (String)**: STRLEN

Roadmap:
  - Advanced data structures (Sets, Sorted Sets)
  - Master-Slave replication
  - Pub/Sub for messaging
  - Performance optimizations
  - Clustering and sharding
*/
package main
