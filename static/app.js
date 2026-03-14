document.addEventListener('DOMContentLoaded', () => {
    const form = document.getElementById('geocode-form');
    const input = document.getElementById('query-input');
    const errorMsg = document.getElementById('error-message');
    const resultCard = document.getElementById('result-card');

    const resQuery = document.getElementById('res-query');
    const resAddress = document.getElementById('res-address');
    const resLat = document.getElementById('res-lat');
    const resLng = document.getElementById('res-lng');
    const resMap = document.getElementById('res-map');

    form.addEventListener('submit', async (e) => {
        e.preventDefault();

        const query = input.value.trim();

        if (!query) {
            showError("Поле запиту не може бути порожнім.");
            return;
        }

        if (query.length < 2) {
            showError("Запит занадто короткий (мінімум 2 символи).");
            return;
        }

        clearError();
        resultCard.classList.add('hidden');

        try {
            const response = await fetch(`/api/geocode?q=${encodeURIComponent(query)}`);
            const data = await response.json();

            if (!response.ok) {
                throw new Error(data.error || "Сталася невідома помилка на сервері.");
            }

            resQuery.textContent = data.query;
            resAddress.textContent = data.address;
            resLat.textContent = data.coordinates.lat;
            resLng.textContent = data.coordinates.lng;
            resMap.href = data.google_maps_url;

            resultCard.classList.remove('hidden');

        } catch (error) {
            showError(error.message);
        }
    });

    function showError(message) {
        input.classList.add('invalid');
        errorMsg.textContent = message;
    }

    function clearError() {
        input.classList.remove('invalid');
        errorMsg.textContent = "";
    }

    input.addEventListener('input', clearError);
});