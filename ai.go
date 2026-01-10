package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/invopop/jsonschema"
	"github.com/openai/openai-go"
)

const SchemaName string = "PokemonHints"
const SchemaDescription string = "A list of hints for a player to guess a Pokemon. Hints should be based on the Pokemon's description."

func generateSchema[T any]() interface{} {
	reflector := jsonschema.Reflector{
		AllowAdditionalProperties: false,
		DoNotReference:            true,
	}
	var v T
	schema := reflector.Reflect(v)
	return schema
}

func structuredChat[T any](message string, schemaName string, schemaDescription string) (any, error) {
	client := openai.NewClient()
	ctx := context.Background()

	structuredOutputSchema := generateSchema[T]()

	schemaParam := openai.ResponseFormatJSONSchemaJSONSchemaParam{
		Name:        schemaName,
		Description: openai.String(schemaDescription),
		Schema:      structuredOutputSchema,
		Strict:      openai.Bool(true),
	}

	chat, err := client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage(message),
		},
		ResponseFormat: openai.ChatCompletionNewParamsResponseFormatUnion{
			OfJSONSchema: &openai.ResponseFormatJSONSchemaParam{
				JSONSchema: schemaParam,
			},
		},
		Model: openai.ChatModelGPT4_1,
	})

	if err != nil {
		return nil, err
	}

	// extract into a well-typed struct
	var structuredOutput T
	_ = json.Unmarshal([]byte(chat.Choices[0].Message.Content), &structuredOutput)
	return structuredOutput, nil
}

type PokemonHints struct {
	Hints []string `json:"pokemon_hints" jsonschema_description:"Hints at the name of the Pokemon, based on its description"`
}

func GeneratePokemonHints(pokemon Pokemon) (*PokemonHints, error) {
	var prompt string = fmt.Sprintf("## %s\n\n", pokemon.Name)
	if strings.TrimSpace(pokemon.IntroText) != "" {
		prompt += fmt.Sprintf("### Intro Text for %s\n\n%s\n\n", pokemon.Name, pokemon.IntroText)
	}
	if strings.TrimSpace(pokemon.PokedexEntry) != "" {
		prompt += fmt.Sprintf("### Pokedex Entry for %s\n\n%s\n\n", pokemon.Name, pokemon.PokedexEntry)
	}
	prompt += "## Instructions\n\nBased on the intro text and on the pokedex entry, please generate 3 to 5 hints for a player to guess who that pokemon is. Please, make sure that the hints are not too obvious, but not too generic."
	response, err := structuredChat[PokemonHints](prompt, SchemaName, SchemaDescription)
	if err != nil {
		return nil, err
	}
	typedResponse, ok := response.(PokemonHints)
	if !ok {
		return nil, errors.New("Error while validating OpenAI response")
	}
	return &typedResponse, nil
}
