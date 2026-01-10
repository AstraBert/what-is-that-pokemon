-- name: GetPokemonById :one
SELECT * FROM pokemons
WHERE id = ? LIMIT 1;