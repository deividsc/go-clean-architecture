-- Database initialization script for golang-clean
-- This script will be executed when MySQL container starts for the first time

USE codely;

-- Create courses table based on the course model
CREATE TABLE IF NOT EXISTS courses (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    duration VARCHAR(50) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

-- Insert some sample data (optional)
-- INSERT INTO courses (id, name, duration) VALUES 
-- ('course-1', 'Introduction to Go', '2h'),
-- ('course-2', 'Clean Architecture', '4h');

