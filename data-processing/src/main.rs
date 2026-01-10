use std::fs;
use sqlx::SqlitePool;
use serde::{Serialize, Deserialize};
use clap::{Parser, command};

const INSERT_QUERY: &str = r#"
INSERT INTO pokemons (name, intro_text, img_url, pokedex_entry)
VALUES (?1, ?2, ?3, ?4)
"#;

/// Upload Pokemon data from a JSONL file to 
/// an SQLite database
#[derive(Parser, Debug)]
#[command(version = "0.1.0")]
#[command(name = "postgres-dv")]
#[command(about, long_about = None)]
struct Args {
    /// JSONL file path
    #[arg(short, long)]
    jsonl: String,

    /// Path to the sqlite database
    #[arg(short, long)]
    db: String,
}

#[derive(Serialize,Deserialize)]
struct Pokemon {
    name: String,
    intro_text: String,
    img_url: String,
    pokedex_entry: String,
}

fn load_data(file_path: String) -> Vec<Pokemon> {
    let content = fs::read_to_string(file_path).expect("Should be able to open and read the provided file path");
    let json_payloads = content.split("\n");
    let mut pokemons: Vec<Pokemon> = vec![];
    for json_payload in json_payloads {
        if json_payload.trim().is_empty() {
            continue;
        }
        let p: Pokemon = serde_json::from_str(json_payload).expect("Could not correctly deserialize string");
        pokemons.push(p);
    }
    pokemons
}

async fn upload_data_to_db(pokemons: Vec<Pokemon>, file_path: String) -> anyhow::Result<()> {
    let pool = SqlitePool::connect(&format!("sqlite:{}", file_path)).await?;
    for pokemon in pokemons {
        sqlx::query(INSERT_QUERY)
            .bind(&pokemon.name)
            .bind(&pokemon.intro_text)
            .bind(&pokemon.img_url)
            .bind(&pokemon.pokedex_entry)
            .execute(&pool)
            .await?;
    }
    Ok(())
}

#[tokio::main]
async fn main() -> anyhow::Result<()> {
    let args = Args::parse();
    let pokemons = load_data(args.jsonl);
    upload_data_to_db(pokemons, args.db).await?;
    Ok(())
}