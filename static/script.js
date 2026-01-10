document.getElementById("new-game-btn").addEventListener("click", async() => {
    const gameContent = document.getElementById("game-content");
    const errorMessage = document.getElementById("error-message");
    const successMessage = document.getElementById("success-message");
    const failureMessage = document.getElementById("failure-message");
    const resultCard = document.getElementById("result-card");
    const loading = document.getElementById("loading");
    const hintsContainer = document.getElementById("hints-container");
    const pokemonNameInput = document.getElementById("pokemon-name-input");
    
    // Clean up the game space from previous game/errors/other stuff
    errorMessage.classList.add("hidden");
    gameContent.classList.add("hidden");
    successMessage.classList.add("hidden");
    failureMessage.classList.add("hidden");
    resultCard.classList.add("hidden");
    
    // Clear previous hints and input
    hintsContainer.innerHTML = '';
    pokemonNameInput.value = '';

    // Start loading animation
    loading.classList.remove("hidden");

    try {
        const response = await fetch("/hints", {
            method: "GET",
        });
        
        // Stop loading animation
        loading.classList.add("hidden");
        
        if (!response.ok) {
            // FIXED: Changed condition - if NOT ok, show error
            const errorContent = document.getElementById("error-content");
            const error = await response.text();
            errorContent.textContent = error;
            errorMessage.classList.remove("hidden");
        } else {
            // Payload containing the data on the Pokemon to guess
            const jsonPayload = await response.json();
            
            // Display hints
            jsonPayload.hints.forEach((hint, index) => {
                const hintElement = document.createElement('div');
                hintElement.className = 'alert alert-info';
                hintElement.innerHTML = `
                    <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" class="stroke-current shrink-0 w-6 h-6">
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"></path>
                    </svg>
                    <span><strong>Hint ${index + 1}:</strong> ${hint}</span>
                `;
                hintsContainer.appendChild(hintElement);
            });
            
            gameContent.classList.remove("hidden");
            document.getElementById("pokemon-id").setAttribute("value", jsonPayload.id.toString());
        }
    } catch (error) {
        loading.classList.add("hidden");
        const errorContent = document.getElementById("error-content");
        errorContent.textContent = error.message;
        errorMessage.classList.remove("hidden");
    }
});

// FIXED: Listen to form submit instead of button click to prevent page reload
document.getElementById("guess-form").addEventListener("submit", async(e) => {
    e.preventDefault(); // Prevent form from reloading the page
    
    const pokemonId = document.getElementById("pokemon-id").value;
    const pokemonIdInt = parseInt(pokemonId, 10);
    const guess = document.getElementById("pokemon-name-input").value.trim();
    const errorMessage = document.getElementById("error-message");
    const resultCard = document.getElementById("result-card");
    const successMessage = document.getElementById("success-message");
    const failureMessage = document.getElementById("failure-message");
    
    // Hide previous messages
    errorMessage.classList.add("hidden");
    successMessage.classList.add("hidden");
    failureMessage.classList.add("hidden");
    
    try {
        const response = await fetch("/checks", {
            method: "POST",
            headers: {"Content-Type": "application/json"},
            body: JSON.stringify({name: guess, id: pokemonIdInt}),
        });
        
        if (!response.ok) {
            const error = await response.text();
            const errorContent = document.getElementById("error-content");
            errorContent.textContent = error;
            errorMessage.classList.remove("hidden");
        } else {
            const jsonPayload = await response.json();
            
            // Show result card
            resultCard.classList.remove("hidden");
            
            // Set Pokemon image
            document.getElementById("pokemon-image").src = jsonPayload.image_url;
            
            if (jsonPayload.success) {
                const correctCount = document.getElementById("correct-count").textContent;
                const correctCountInt = parseInt(correctCount, 10);
                const incremented = correctCountInt + 1;
                successMessage.classList.remove("hidden");
                document.getElementById("correct-count").textContent = incremented.toString();
            } else {
                const wrongCount = document.getElementById("wrong-count").textContent;
                const wrongCountInt = parseInt(wrongCount, 10);
                const incremented = wrongCountInt + 1;
                document.getElementById("correct-name").textContent = jsonPayload.correct_name;
                failureMessage.classList.remove("hidden");
                document.getElementById("wrong-count").textContent = incremented.toString();
            }
        }
    } catch (error) {
        const errorContent = document.getElementById("error-content");
        errorContent.textContent = error.message;
        errorMessage.classList.remove("hidden");
    }
});