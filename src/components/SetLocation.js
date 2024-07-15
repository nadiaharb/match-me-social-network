import React, { useState, useEffect,useContext } from "react";

import axios from '../axiosConfig'; // Adjust the path as per your axios configuration
import { AuthContext } from './AuthContext';
import { GO_SERVER } from '../config';
import { useNavigate } from "react-router-dom";



const SetLocation = () => {
    const { authState } = useContext(AuthContext);
    const userId = authState.userID;
    const navigate = useNavigate();

    const [currentLocation, setCurrentLocation] = useState('');
    const [radius, setRadius] = useState('');
    const [cities, setCities] = useState([
        "Tallinn", "Tartu", "Pärnu", "Narva", "Viljandi", "Paide", "Rakvere", 
        "Võru", "Jõhvi", "Haapsalu", "Keila", "Kuressaare", "Valga", 
        "Tapa", "Põlva", "Jõgeva", "Türi", "Elva", "Rapla", "Paldiski"
    ]);

    useEffect(() => {
        const fetchLocation = async () => {
            try {
                const response = await axios.get(`${GO_SERVER}/api/users/${userId}/location`);
                const { location, radius } = response.data;
                setCurrentLocation(location);
                setRadius(radius);

                // Add the current location to the dropdown if it's not already present
                if (location && !cities.includes(location)) {
                    setCities(prevCities => [...prevCities, location]);
                }
            } catch (error) {
                console.error('Error fetching location:', error);
            }
        };

        fetchLocation();
    }, [userId, cities]);

    const handleSubmit = async (event) => {
        event.preventDefault();
        const location = event.target.city.value;
        const radius = event.target.radius.value;
        console.log('Selected City:', location);
        console.log('Radius:', radius);

        try {
            await axios.put(`${GO_SERVER}/api/users/${userId}/location`, {
                user_id: userId,
                location: location,
                radius: parseInt(radius, 10),
            });

            console.log('Location set successfully:', { location, radius });
            navigate(`/me`);
        } catch (error) {
            console.error('Error setting location:', error);
        }
    };

    const handleLocationChange = (event) => {
        setCurrentLocation(event.target.value);
    };

    const handleRadiusChange = (event) => {
        setRadius(event.target.value);
    };

    return (
        <div>
            <h2>Set Location</h2>
            <form onSubmit={handleSubmit}>
                <label htmlFor="city">Select City/Town:</label>
                <select id="city" name="city" value={currentLocation} onChange={handleLocationChange}>
                    {cities.map((city, index) => (
                        <option key={index} value={city}>{city}</option>
                    ))}
                </select>

                <label htmlFor="radius">Radius (km):</label>
                <input type="number" id="radius" name="radius" min="30" required value={radius} onChange={handleRadiusChange} />

                <button type="submit">Set Location</button>
            </form>
        </div>
    );
};


export default SetLocation;
