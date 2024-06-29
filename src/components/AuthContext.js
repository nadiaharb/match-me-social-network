import React, { createContext, useState } from 'react';

// Create the auth context
const AuthContext = createContext();

const AuthProvider = ({ children }) => {
    const [isAuthenticated, setIsAuthenticated] = useState(false);
    // 
    const setAuth = (authState) => {
        setIsAuthenticated(authState);
    };

    return (
        <AuthContext.Provider value={{ isAuthenticated, setAuth }}>
            {children}
        </AuthContext.Provider>
    );
};

export { AuthContext, AuthProvider };