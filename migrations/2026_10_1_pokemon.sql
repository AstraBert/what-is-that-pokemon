CREATE TABLE IF NOT EXISTS pokemons
(
    id INTEGER PRIMARY KEY NOT NULL,
    name TEXT NOT NULL,
    intro_text  TEXT NOT NULL,
    img_url TEXT NOT NULL,
    pokedex_entry TEXT NOT NULL
);