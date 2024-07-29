import React, { useState, useEffect,useContext } from "react";
import '../css/setLocation.css'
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
        //console.log('Selected City:', location);
        //console.log('Radius:', radius);

        try {
            await axios.put(`${GO_SERVER}/api/users/${userId}/location`, {
                user_id: userId,
                location: location,
                radius: parseInt(radius, 10),
            });

            //console.log('Location set successfully:', { location, radius });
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
        <div className="container bootstrap snippets bootdey location">
            <h1 className="text-primary">Set Location</h1>
            <hr></hr>
            <div className="row">
            <div className="col-md-9 personal-info">    
            <form onSubmit={handleSubmit} className="form-horizontal">
            <div className="form-group">
                <label className="col-lg-3 control-label">Select City/Town:</label>
                <div className="col-lg-8">
              <div className="ui-select">
                <select id="city" className="form-control" name="city" value={currentLocation} onChange={handleLocationChange}>
                    {cities.map((city, index) => (
                        <option key={index} value={city}>{city}</option>
                    ))}
                </select>
                </div>
                </div>
            </div>
            <div className="form-group">
                <label className="col-lg-3 control-label">Radius (km):</label>
                <div className="col-lg-8">
                <input className="form-control" type="number" id="radius" name="radius" min="30" required value={radius} onChange={handleRadiusChange} />
                </div>
                
            </div>
                <button type="submit" className="btn btn-default">Set Location</button>
            </form>
            </div>
        </div>
    </div>
    );
};


export default SetLocation;
