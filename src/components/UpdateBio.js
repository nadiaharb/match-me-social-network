import React, { useEffect, useState } from 'react';
import axios from 'axios';
import { useParams, useNavigate } from 'react-router-dom';

const GO_SERVER = 'http://localhost:8080'; // Replace with your actual server URL

const UpdateBio = () => {
    const [formData, setFormData] = useState({});
    const [isLoading, setIsLoading] = useState(true);
    const { userId } = useParams();
    const navigate=useNavigate()
    useEffect(() => {
        const fetchBioFields = async () => {
            try {
                // Fetch bio data from the server
                const response = await axios.get(`${GO_SERVER}/api/users/${userId}/fullbio`);
                const bioData = response.data;
               
                // Initialize formData with fetched bio data
                setFormData(bioData);
                setIsLoading(false);
            } catch (error) {
                console.error('Error fetching bio fields:', error);
            }
        };

        fetchBioFields();
    }, [userId]);

    const handleChange = (e) => {
        const { name, value } = e.target;
        setFormData((prevFormData) => ({
            ...prevFormData,
            [name]: value,
        }));
    };

    const handleSubmit = async (e) => {
        e.preventDefault();
         // Count the number of filled fields
         const filledFieldsCount = Object.keys(formData).filter(key => {
            const value = formData[key];
            if (value !== null && value!=='') {
              //  console.log(`${key}: ${value}`);
                return true; 
            }
            return false; 
        }).length;
           //console.log(filledFieldsCount)
         // Check if at least 5 fields are filled
         if (filledFieldsCount < 6) {
             alert('Please fill at least 5 fields so we can match u better');
             return; // Prevent form submission if condition not met
         }
        try {

            // Send updated bio data to the server
            await axios.put(`${GO_SERVER}/api/users/${userId}/bio`, formData);
            //alert('Bio updated successfully');
            navigate(`/users/${userId}`); // Redirect to the user's page
        } catch (error) {
            console.error('Error updating bio:', error);
            alert('Failed to update bio');
        }
    };
    const handleCancel = () => {
        navigate(`/users/${userId}`); // Navigate back to user profile page on cancel
    };
    if (isLoading) {
        return <div>Loading...</div>;
    }

    return (
        <div>
            <h1>Update Bio</h1>
            <form onSubmit={handleSubmit}>
                {Object.keys(formData).filter(key => key !== 'UserID').map((key) => (
                    <div key={key}>
                        <label htmlFor={key}>{key}:</label>
                        <input
                            type="text"
                            id={key}
                            name={key}
                            value={formData[key] || ''}
                            onChange={handleChange}
                        />
                    </div>
                ))}
                <button type="submit">Update Bio</button>
                <button type="button" onClick={handleCancel}>Cancel</button>
                
            </form>
        </div>
    );
};

export default UpdateBio;
