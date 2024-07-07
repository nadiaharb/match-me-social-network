import React, { useContext, useState, useEffect } from 'react';
import { Navigate, useLocation } from 'react-router-dom';
import { AuthContext } from './AuthContext';

const ProtectedRoute = ({ children }) => {
    const authState = useContext(AuthContext);
    const [delayedRender, setDelayedRender] = useState(false);

    useEffect(() => {
        const timer = setTimeout(() => setDelayedRender(true), 1000);
        return () => clearTimeout(timer);
    }, []);
    const location = useLocation();
    //console.log('ProtectedRoute authState:', authState); // Debug log
    if (!delayedRender || authState.authState.isLoading) {
        return <div>Loading...</div>; // or a loading spinner
    }
    console.log(`Protected route:${Object.keys(authState)}; authState: ${authState.authState} isAuth: ${authState.isAuthenticated}`)
    if (!authState.authState.isAuthenticated) {
        // Redirect to login, but save the location they were trying to access
        return <Navigate to="/login" state={{ from: location }} replace />;
    }
    return children;
};

export default ProtectedRoute;  