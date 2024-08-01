import React, { createContext, useState, useEffect } from 'react';
import { GO_SERVER } from '../config';

// Create the auth context
export const AuthContext = createContext();

export const AuthProvider = ({ children }) => {

    // Auth state by default is false
    const [authState, setAuthState] = useState({
        isAuthenticated: false,
        userID: null,
        isLoading: true
    });

    const updateAuthState = (newState) => {
        setAuthState(prevState => ({ ...prevState, ...newState }));
    };
    const checkAuth = async () => {
        try {
            const response = await fetch(`${GO_SERVER}/api/validate-token`, {
                method: 'GET',
                credentials: 'include',
            });

            if (response.ok) {
                const data = await response.json();
               // console.log("Auth Response is OK")
                setAuthState({
                    isAuthenticated: true,
                    userID: data.userID,
                    isLoading: false
                });
            } else {
                setAuthState({
                    isAuthenticated: false,
                    userID: null,
                    isLoading: false
                });
            }
        } catch (error) {
            console.error('Error validating token:', error);
            setAuthState({
                isAuthenticated: false,
                userID: null,
                isLoading: false
            });
        }
    };

    // This side-effect is triggered when the component mounts. In otherwords, each time AuthContext wrapper is parsed (each navigation), we set authentication if cookie is valid
    useEffect(() => {
        const fetchAuth = async () => {
            await checkAuth();

        };

        fetchAuth();
        //console.log('Auth state:', authState); // Debug log
    }, []);

    /*const getCookie = (name) => {
        const value = `; ${document.cookie}`;
        const parts = value.split(`; ${name}=`);
        if (parts.length === 2) return parts.pop().split(';').shift();
    };*/

    return (
        <AuthContext.Provider value={{ authState, setAuthState: updateAuthState }}>
            {children}
        </AuthContext.Provider>
    );
};

