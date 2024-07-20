import React, { useState,useEffect } from 'react';
import Modal from 'react-modal';
//import axios from 'axios';
import axios from "../axiosConfig"
const GO_SERVER="http://localhost:8080"



const UpdateProfileModal = ({ userId, isOpen, onClose, existingName, existingAboutMe, existingProfilePic, onProfileUpdate }) => {
    const [name, setName] = useState('');
    const [aboutMe, setAboutMe] = useState('');
    const [profilePic, setProfilePic] = useState(null);
    const maxAboutMeLength = 200; //

    useEffect(() => {
        // Initialize the state with existing user data
        setName(existingName || '');
        setAboutMe(existingAboutMe || '');
        // Note: profilePic will be set when the user selects a new file
    }, [existingName, existingAboutMe, existingProfilePic]);

    const handleNameChange = (e) => {
        setName(e.target.value);
    };

    const handleAboutMeChange = (e) => {
        setAboutMe(e.target.value);
    };

    const handleProfilePicChange = (e) => {
        // Handle file upload and set profilePic state
        const file = e.target.files[0];
        setProfilePic(file);
    };

    const handleSubmit = async (e) => {
        e.preventDefault();

        try {
            const formData = new FormData();
            formData.append('name', name);
            formData.append('aboutMe', aboutMe);
            if (profilePic) {
                formData.append('profilePic', profilePic);
            }
            
            const response =await axios.put(`${GO_SERVER}/api/users/${userId}/profile`, formData, {
                headers: {
                    'Content-Type': 'multipart/form-data'
                }
            });
           
            onProfileUpdate(response.data);
            // Close modal after successful update
            onClose();
        } catch (error) {
            console.error('Error updating profile:', error);
        }
    };

    return (
        <Modal isOpen={isOpen} onRequestClose={onClose}>
            <h2>Update Profile</h2>
            <form onSubmit={handleSubmit}>
      <div>
        <label>Name:</label>
        <input type="text" value={name} onChange={handleNameChange} />
      </div>
      <div>
        <label>About Me:</label>
        <textarea
          value={aboutMe}
          onChange={handleAboutMeChange}
          maxLength={maxAboutMeLength}
          placeholder="Tell us about yourself..."
        />
        <p>{maxAboutMeLength - aboutMe.length} characters remaining</p>
      </div>
      <div>
        <label>Profile Picture:</label>
        <input type="file" onChange={handleProfilePicChange} />
      </div>
      <button type="submit">Update</button>
      <button type="button" onClick={onClose}>Cancel</button>
    </form>
        </Modal>
    );
};

export default UpdateProfileModal;
