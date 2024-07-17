import React, { useEffect, useState, useContext } from 'react';
//import axios from 'axios';
import axios from "../axiosConfig"
import { useParams, useNavigate } from 'react-router-dom';
import { AuthContext } from './AuthContext';

import { GO_SERVER } from '../config';

const UpdateBio = () => {
    const { authState } = useContext(AuthContext);
    const [formData, setFormData] = useState({});
    const [isLoading, setIsLoading] = useState(true);
    const [importantFields, setImportantFields] = useState({});
    const userId = authState.userID;
    const navigate = useNavigate();

    useEffect(() => {
        const fetchData = async () => {
            try {
                const [bioResponse, importantFieldsResponse] = await Promise.all([
                    axios.get(`${GO_SERVER}/api/users/${userId}/fullbio`),
                    axios.get(`${GO_SERVER}/api/users/${userId}/important_fields`)
                ]);

                const bioData = bioResponse.data;
                 // Initialize formData with fetched bio data
                 setFormData(bioData);

                // Initialize important fields state with fetched data
                const initialImportantFields = {};
                if (importantFieldsResponse.data && importantFieldsResponse.data.field_names) {
                    importantFieldsResponse.data.field_names.forEach(field => {
                        const cleanedFieldName = field.replace(/[{}]/g, '').trim();
                        initialImportantFields[cleanedFieldName] = true;
                    });
                }

                setImportantFields(initialImportantFields);

                setIsLoading(false);
            } catch (error) {
                console.error('Error fetching data:', error);
                setIsLoading(false);
            }
        };

        fetchData();
    }, [userId]);

    const handleChange = (e) => {
        const { name, value } = e.target;
        setFormData(prevFormData => ({
            ...prevFormData,
            [name]: value,
        }));
    };

    const handleCheckboxChange = (e) => {
        const { name, checked } = e.target;
        setImportantFields(prevImportantFields => ({
            ...prevImportantFields,
            [name]: checked,
        }));
    };

    const handleSubmit = async (e) => {
       
        e.preventDefault();
        // Count the number of filled fields
        const filledFieldsCount = Object.keys(formData).filter(key => {
            const value = formData[key];
            if (value !== null && value !== '') {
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
            // Collect fields marked as important]\
           
            const importantFieldsArray = Object.keys(importantFields).filter(key => importantFields[key]);
            // Update bio data
            await axios.put(`${GO_SERVER}/api/users/${userId}/bio`, formData);

            

            // Update important fields
            await axios.put(`${GO_SERVER}/api/users/${userId}/important_fields`, { fields: importantFieldsArray });

            navigate(`/me`);
        } catch (error) {
            console.error('Error updating bio:', error);
            alert('Failed to update bio');
        }
    };

    const handleCancel = () => {
        navigate(`/me`);
    };

    if (isLoading) {
        return <div>Loading...</div>;
    }

    return (
        <div>
            <h1>Update Bio</h1>
            <form onSubmit={handleSubmit}>
                {Object.keys(formData).map((key) => (
                    <div key={key}>
                        <label htmlFor={key}>{key.replace(/([a-z])([A-Z])/g, '$1 $2').toLowerCase()}:</label>
                        <input
                            type="text"
                            id={key}
                            name={key}
                            value={formData[key] || ''}
                            onChange={handleChange}
                        />
                        <input
                            type="checkbox"
                            id={`${key}-important`}
                            name={key}
                            checked={importantFields[key] || false}
                            onChange={handleCheckboxChange}
                        />
                        <label htmlFor={`${key}-important`}>Important</label>
                    </div>
                ))}
                <button type="submit">Update Bio</button>
                <button type="button" onClick={handleCancel}>Cancel</button>
            </form>
        </div>
    );
};


export default UpdateBio;
