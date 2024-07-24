import React, { useState, useEffect } from 'react';
import '../../css/ImageCarousel.css'; 


const ImageCarousel = () => {
  const images = [
    { src: "http://localhost:8080/public/static/media/logo.png", alt: "Logo 1" },
    { src: "http://localhost:8080/public/static/media/fr1.jpg", alt: "Logo 2" },
    { src: "http://localhost:8080/public/static/media/fr2.jpeg", alt: "Logo 3" },
    { src: "http://localhost:8080/public/static/media/fr3.webp", alt: "Logo 3" }
  ];

  const [currentIndex, setCurrentIndex] = useState(0);

  useEffect(() => {
    const interval = setInterval(() => {
      setCurrentIndex((prevIndex) => (prevIndex + 1) % images.length);
    }, 3000); // Change image every 3 seconds

    return () => clearInterval(interval);
  }, [images.length]);

  return (
    <div className="carousel-container">
      {images.map((image, index) => (
        <div
          key={index}
          className={`carousel-item ${index === currentIndex ? 'active' : ''}`}
        >
          <img
            src={image.src}
            alt={image.alt}
            className="carousel-image"
          />
        </div>
      ))}
    </div>
  );
};

export default ImageCarousel;
