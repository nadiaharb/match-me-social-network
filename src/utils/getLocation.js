//AIzaSyDE1hu_PzY2NNjuZXWGrr7mmBQoX7y7kh0

export function getUserLocation() {
  return new Promise((resolve, reject) => {
      if (navigator.geolocation) {
          navigator.geolocation.getCurrentPosition(
              function(position) {
                  const latitude = position.coords.latitude;
                  const longitude = position.coords.longitude;
                 // console.log("Latitude:", latitude);
                 // console.log("Longitude:", longitude);

                  // Fetch location name based on latitude and longitude using Google Maps API
                  fetch(`https://maps.googleapis.com/maps/api/geocode/json?latlng=${latitude},${longitude}&key=AIzaSyDE1hu_PzY2NNjuZXWGrr7mmBQoX7y7kh0`)
                      .then(response => {
                          if (!response.ok) {
                              throw new Error('Network response was not ok ' + response.statusText);
                          }
                          return response.json();
                      })
                      .then(data => {
                          if (data.results && data.results.length > 0) {
                             // console.log(data.results);
                              const addressComponents = data.results[0].address_components;
                              let cityName = '';

                              // Loop through address components to find the city name (locality) or administrative area
                              for (let component of addressComponents) {
                                  if (component.types.includes('locality') || 
                                  component.types.includes('political') ) {
                                      cityName = component.long_name;
                                      break; // Stop looping once city name is found
                                  }
                              }

                             // console.log("City Name:", cityName);
                              resolve(cityName);
                          } else {
                              console.error("No location found for the given coordinates.");
                              resolve(null); // Resolve with null if no location found
                          }
                      })
                      .catch(error => {
                          console.error('Error fetching location:', error);
                          reject(error); // Reject with the error
                      });
              },
              function(error) {
                  // Error callback
                  console.error("Error getting user location:", error);
                  reject(error); // Reject with the error
              }
          );
      } else {
          console.error("Geolocation is not supported by this browser.");
          reject(new Error("Geolocation is not supported by this browser.")); // Reject with an error
      }
  });
}
