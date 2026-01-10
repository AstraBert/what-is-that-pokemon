# What is that Pokemon?

Guess Pokemons based on hints!

## Overview

This is a simple web application built in Go (and some vanilla HTML and Javascript), that lets the player guess the Pokemon based on 3 to 5 hints that an LLM extracted from the Pokemon's intro text and Pokedex Entry.

All the data on Pokemons are stored within the [data](./data/) directory, and come from [a super cool Pokemon card explorer app](https://github.com/bhavnicksm/pokemon-card-explorer).

With the [data-processing](./data-processing/) CLI app (built in Rust and powered by SQLx), we upload the JSON data to an SQLite DB, that will serve as a database for our Go application:

```bash
# export the DB url
export DATABASE_URL=sqlite:pokemon.db
# create database
sqlx database create
# run migrations
sqlx migrate run
# build the data-processing app
cd data-processing && cargo build && cd ..
# run data transformation
./data-processing/target/debug/data-processing --jsonl data/pokemondb_data.jsonl --db pokemon.db
```

Once the data are uploaded in the `pokemon.db` SQLite database, you can export your OpenAI API key (will be needed to generate the hints):

```bash
export OPENAI_API_KEY="..."
```

And then you can run the web application (it will be available on port 4000):

```bash
go run .
```

The web application follows this sequence:

```mermaid
    Frontend->>+Backend: Game starts, GET /hints
    Backend-->>+DB: Retrieve random Pokemon
    DB-->-Backend: Pokemon details
    Backend-->>+OpenAI: Generate Hints from Pokemon description
    OpenAI-->>-Backend: Hints generated
    Backend-->>-Frontend: Hints Generated
    Frontend->>+Backend: User guessed, POST /checks
    Backend-->>+DB: Retrieve Pokemon by ID to check details
    DB-->-Backend: Pokemon details
    Backend-->>-Frontend: Checked user's guees, return results
```

## Run with Docker

You can pull and run this application with a Docker image (works on Linux-based OS systems with AMD64 architecture):

```bash
docker pull ghcr.io/astrabert/what-is-that-pokemon:main
docker run -p 4000:4000 -env="OPENAI_API_KEY=..." ghcr.io/astrabert/what-is-that-pokemon:main
```

Or you can build you own image from this repository:

```bash
git clone https://github.com/AstraBert/what-is-that-pokemon
cd what-is-that-pokemon
docker build . -t what-is-that-pokemon
docker run -p 4000:4000 -env="OPENAI_API_KEY=..." what-is-that-pokemon:main
```