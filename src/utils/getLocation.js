
//Found this on the forum
//not sure if we can use this library
function getUserLocation() {

    if (navigator.geolocation) {
      
        navigator.geolocation.getCurrentPosition(
            function(position) {
                // Success callback
                const latitude = position.coords.latitude;
                const longitude = position.coords.longitude;
                console.log("Latitude:", latitude);
                console.log("Longitude:", longitude);

                // Fetch location name based on latitude and longitude
                fetch(`https://api.mapbox.com/geocoding/v5/mapbox.places/${longitude},${latitude}.json?access_token=YOUR_MAPBOX_ACCESS_TOKEN`)
                    .then(response => {
                        if (!response.ok) {
                            throw new Error('Network response was not ok ' + response.statusText);
                        }
                        return response.json();
                    })
                    .then(data => {
                        if (data.features && data.features.length > 0) {
                            const locationName = data.features[0].place_name;
                            console.log("Location Name:", locationName);
                            return locationName; // Return the location name
                        } else {
                            console.error("No location found for the given coordinates.");
                            return null;
                        }
                    })
                    .catch(error => {
                        console.error('Error fetching location:', error);
                        return null;
                    });
            },
            function(error) {
                // Error callback
                console.error("Error getting user location:", error);
                return null;
            }
        );
    } else {
        console.error("Geolocation is not supported by this browser.");
        return null;
    }
}

// Example usage
const locationName = getUserLocation();
if (locationName) {
    console.log("User location:", locationName);
} else {
    console.log("Failed to fetch user location.");
}