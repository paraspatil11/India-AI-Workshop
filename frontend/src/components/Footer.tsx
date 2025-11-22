import { useState } from 'react';
import { useNavigate } from 'react-router-dom';

const Footer = () => {
  const navigate = useNavigate();

  return (
    <footer className="bg-gray-900 text-white py-12">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div className="flex flex-col md:flex-row justify-between items-center">
          <div className="mb-4 md:mb-0">
            <h3 className="text-2xl font-bold mb-2">AppDirect India AI Workshop</h3>
            <p className="text-gray-400">Building the future of AI together</p>
          </div>
          <button
            onClick={() => navigate('/admin')}
            className="px-6 py-2 bg-primary-600 hover:bg-primary-700 rounded-lg font-semibold transition-colors"
          >
            Admin Login
          </button>
        </div>
        <div className="mt-8 pt-8 border-t border-gray-800 text-center text-gray-400 text-sm">
          <p>&copy; {new Date().getFullYear()} AppDirect India. All rights reserved.</p>
        </div>
      </div>
    </footer>
  );
};

export default Footer;

