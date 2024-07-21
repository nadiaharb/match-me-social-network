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
        <div class="container bootstrap snippets bootdey location">
            <h1 class="text-primary">Set Location</h1>
            <hr></hr>
            <div class="row">
            <div class="col-md-9 personal-info">    
            <form onSubmit={handleSubmit} class="form-horizontal">
            <div class="form-group">
                <label class="col-lg-3 control-label">Select City/Town:</label>
                <div class="col-lg-8">
              <div class="ui-select">
                <select id="city" class="form-control" name="city" value={currentLocation} onChange={handleLocationChange}>
                    {cities.map((city, index) => (
                        <option key={index} value={city}>{city}</option>
                    ))}
                </select>
                </div>
                </div>
            </div>
            <div class="form-group">
                <label class="col-lg-3 control-label">Radius (km):</label>
                <div class="col-lg-8">
                <input class="form-control" type="number" id="radius" name="radius" min="30" required value={radius} onChange={handleRadiusChange} />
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
/*
<div class="container bootstrap snippets bootdey">
    <h1 class="text-primary">Edit Profile</h1>
      <hr>
	<div class="row">
      <!-- left column -->
      <div class="col-md-3">
        <div class="text-center">
          <img src="https://bootdey.com/img/Content/avatar/avatar7.png" class="avatar img-circle img-thumbnail" alt="avatar">
          <h6>Upload a different photo...</h6>
          
          <input type="file" class="form-control">
        </div>
      </div>
      
      <!-- edit form column -->
      <div class="col-md-9 personal-info">
        <div class="alert alert-info alert-dismissable">
          <a class="panel-close close" data-dismiss="alert">×</a> 
          <i class="fa fa-coffee"></i>
          This is an <strong>.alert</strong>. Use this to show important messages to the user.
        </div>
        <h3>Personal info</h3>
        
        <form class="form-horizontal" role="form">
          <div class="form-group">
            <label class="col-lg-3 control-label">First name:</label>
            <div class="col-lg-8">
              <input class="form-control" type="text" value="dey-dey">
            </div>
          </div>
          <div class="form-group">
            <label class="col-lg-3 control-label">Last name:</label>
            <div class="col-lg-8">
              <input class="form-control" type="text" value="bootdey">
            </div>
          </div>
          <div class="form-group">
            <label class="col-lg-3 control-label">Company:</label>
            <div class="col-lg-8">
              <input class="form-control" type="text" value="">
            </div>
          </div>
          <div class="form-group">
            <label class="col-lg-3 control-label">Email:</label>
            <div class="col-lg-8">
              <input class="form-control" type="text" value="janesemail@gmail.com">
            </div>
          </div>
          <div class="form-group">
            <label class="col-lg-3 control-label">Time Zone:</label>
            <div class="col-lg-8">
              <div class="ui-select">
                <select id="user_time_zone" class="form-control">
                  <option value="Hawaii">(GMT-10:00) Hawaii</option>
                  <option value="Alaska">(GMT-09:00) Alaska</option>
                  <option value="Pacific Time (US &amp; Canada)">(GMT-08:00) Pacific Time (US &amp; Canada)</option>
                  <option value="Arizona">(GMT-07:00) Arizona</option>
                  <option value="Mountain Time (US &amp; Canada)">(GMT-07:00) Mountain Time (US &amp; Canada)</option>
                  <option value="Central Time (US &amp; Canada)" selected="selected">(GMT-06:00) Central Time (US &amp; Canada)</option>
                  <option value="Eastern Time (US &amp; Canada)">(GMT-05:00) Eastern Time (US &amp; Canada)</option>
                  <option value="Indiana (East)">(GMT-05:00) Indiana (East)</option>
                </select>
              </div>
            </div>
          </div>
        </form>
      </div>
  </div>
</div>
<hr>*/