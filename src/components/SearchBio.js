import React, { useEffect, useState, useContext } from 'react';
import axios from "../axiosConfig"
import { useParams, useNavigate } from 'react-router-dom';
import { AuthContext } from './AuthContext';
import '../css/updateBio.css'
import { GO_SERVER } from '../config';
import { OnlineUsersContext } from '../utils/getStatus';

const UpdateSearchBio = () => {
    const { authState } = useContext(AuthContext);
    const [formData, setFormData] = useState({});
    const [isLoading, setIsLoading] = useState(true);
    const [importantFields, setImportantFields] = useState({});
    const userId = authState.userID;
    const navigate = useNavigate();
    const onlineUsers = useContext(OnlineUsersContext);
    useEffect(() => {
        //console.log('Updated online users:', onlineUsers);
    }, [onlineUsers]);

    useEffect(() => {
        if (!authState.isLoading) {
            const userId = authState.userID;
            const fetchData = async () => {
                try {
                    const [bioResponse, importantFieldsResponse] = await Promise.all([
                        axios.get(`${GO_SERVER}/api/users/${userId}/full_search_bio`),
                        axios.get(`${GO_SERVER}/api/users/${userId}/important_fields`)
                    ]);

                    const bioData = bioResponse.data;
                   // console.log(bioResponse.data)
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
        }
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
            alert('Please fill in at least 5 fields so that we can find proper matches for you');
            return; // Prevent form submission if condition not met
        }


        try {
            // Collect fields marked as important]\

            const importantFieldsArray = Object.keys(importantFields).filter(key => importantFields[key]);
            // Update bio data
            await axios.put(`${GO_SERVER}/api/users/${userId}/search_bio`, formData);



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
        <div className="container bootstrap snippets bootdey bio">
            <h1 className="text-primary">Tell Us What You are Looking For</h1>
            <hr></hr>
            <div className="row">
                <div className="col-md-9 personal-info">
                    <form onSubmit={handleSubmit} className="form-horizontal">
                        <div className="form-group header-row bio-form">
                            <div className="col-lg-3">
                                <strong></strong>
                            </div>
                            <div className="col-lg-7">
                                <strong></strong>
                            </div>
                            <div className="col-lg-2">
                                <strong>Mark As Important</strong>
                            </div>
                        </div>
                        {Object.keys(formData).map((key) => {
                            // Exclude the UserID field
                            if (key !== 'UserID') {
                                return (
                                    <div key={key} className="form-group bio-form">
                                        <label className="col-lg-3 control-label" htmlFor={key}>
                                            {key === "Children"
                                                ? `${key
                                                    .replace(/([a-z])([A-Z])/g, '$1 $2')
                                                    .toLowerCase()
                                                    .split(' ')
                                                    .map(word => word.charAt(0).toUpperCase() + word.slice(1))
                                                    .join(' ')} (Yes/No)`
                                                : key
                                                    .replace(/([a-z])([A-Z])/g, '$1 $2')
                                                    .toLowerCase()
                                                    .split(' ')
                                                    .map(word => word.charAt(0).toUpperCase() + word.slice(1))
                                                    .join(' ')
                                            }:
                                        </label>
                                        <div className="col-lg-7">
                                            <input
                                                className="form-control"
                                                type="text"
                                                id={key}
                                                name={key}
                                                value={formData[key] || ''}
                                                onChange={handleChange}
                                            />
                                        </div>
                                        <div className="col-lg-2">
                                            <input
                                                type="checkbox"
                                                id={`${key}-important`}
                                                name={key}
                                                checked={importantFields[key] || false}
                                                onChange={handleCheckboxChange}
                                            />
                                        </div>
                                    </div>
                                );
                            }
                            return null; // Render nothing for UserID
                        })}
                        <button type="submit" className="btn btn-default" style={{ marginTop: '5rem' }}>Update</button>
                        <button type="button" className="btn btn-default" onClick={handleCancel}>Cancel</button>
                    </form>
                </div>
            </div>
        </div>


    );
};


export default UpdateSearchBio;

