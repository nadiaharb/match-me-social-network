import React, { useState,useEffect } from 'react';
import Modal from 'react-modal';
import '../css/modal.css'
import axios from "../axiosConfig"
const GO_SERVER="http://localhost:8080"



const UpdateProfileModal = ({ userId, isOpen, onClose, existingName, existingAboutMe, existingProfilePic, onProfileUpdate }) => {
    const [name, setName] = useState('');
    const [aboutMe, setAboutMe] = useState('');
    const [profilePic, setProfilePic] = useState(null);
    const maxAboutMeLength = 200; //
    const [resetProfilePic, setResetProfilePic] = useState(false);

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
   
  const handleProfilePicReset = async(e) => {
    e.preventDefault()
   
    try {
    
      const formData = new FormData();
      formData.append('name', name);
      formData.append('aboutMe', aboutMe);
      
      
        formData.append('resetProfilePic', 'true'); // Indicate to the backend to reset to default
    
    
      const response = await axios.put(`${GO_SERVER}/api/users/${userId}/profile`, formData, {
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
    const handleSubmit = async (e) => {
        e.preventDefault();

        try {
            const formData = new FormData();
            formData.append('name', name);
            formData.append('aboutMe', aboutMe);
         
             if (profilePic) {
              formData.append('profilePic', profilePic);
              formData.append('resetProfilePic', 'false');
          }
          
            const response = await axios.put(`${GO_SERVER}/api/users/${userId}/profile`, formData, {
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
        <Modal
            isOpen={isOpen}
            onRequestClose={onClose}
            className="custom-modal-content"
            overlayClassName="custom-modal-overlay"
            ariaHideApp={false} 
        >
         <div className="container bootstrap snippets bootdey">
        <h1 className="text-primary">Edit Profile</h1>
       <hr></hr>
        <div className="row">
          <div className="col-md-3">
            <div className="text-center">
              <img src={`${GO_SERVER}${existingProfilePic}`} className="avatar img-circle img-thumbnail" alt="avatar"/>
              <h6>Upload a different photo...</h6>
              <input type="file" className="form-control"  onChange={handleProfilePicChange} />
              <button type="button" className="btn btn-danger mt-2" style={{marginTop: '2rem', background:'red'}} onClick={handleProfilePicReset}>Reset Photo</button>
            </div>
          </div>
          <div className="col-md-9 personal-info">
          <h3>Personal info</h3>
          <form onSubmit={handleSubmit} className="form-horizontal">
            <div className="form-group">
              <label className="col-lg-3 control-label">Name:</label>
              <div className="col-lg-8">
                <input className="form-control" type="text" value={name} onChange={handleNameChange} />
              </div>
            </div>
            <div className="form-group">
              <label className="col-lg-3 control-label">About Me:</label>
              <div className="col-lg-8">
                <textarea
                  className="form-control"
                  type="text"
                  value={aboutMe}
                  onChange={handleAboutMeChange}
                  maxLength={maxAboutMeLength}
                  placeholder="Tell us about yourself..."
                  style={{height:'10rem'}}
                />
              </div>
            </div>
            
            <button type="submit" className="btn btn-default">Update</button>
         
          </form>
          </div>
        </div>
      </div>
        </Modal>
    );
};

export default UpdateProfileModal;

