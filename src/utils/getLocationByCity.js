export async function getLatLngByCity(cityName) {
    const apiKey = 'AIzaSyDE1hu_PzY2NNjuZXWGrr7mmBQoX7y7kh0';  //move to env
    const url = `https://maps.googleapis.com/maps/api/geocode/json?address=${encodeURIComponent(cityName)}&key=${apiKey}`;

    try {
        const response = await fetch(url);
        if (!response.ok) {
            throw new Error('Network response was not ok ' + response.statusText);
        }
        const data = await response.json();
        if (data.results && data.results.length > 0) {
            const location = data.results[0].geometry.location;
            const latitude = location.lat;
            const longitude = location.lng;
            return { latitude, longitude };
        } else {
            throw new Error('No location found for the given city');
        }
    } catch (error) {
        console.error('Error fetching location:', error);
        throw error;
    }
}