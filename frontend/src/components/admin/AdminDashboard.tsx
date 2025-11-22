import { useState } from 'react';
import { motion } from 'framer-motion';
import AttendeesList from './AttendeesList';
import SpeakersManagement from './SpeakersManagement';
import SessionsManagement from './SessionsManagement';
import Analytics from './Analytics';

interface AdminDashboardProps {
  onLogout: () => void;
}

type TabType = 'attendees' | 'speakers' | 'sessions' | 'analytics';

const AdminDashboard = ({ onLogout }: AdminDashboardProps) => {
  const [activeTab, setActiveTab] = useState<TabType>('attendees');

  const tabs = [
    { id: 'attendees' as TabType, label: 'Attendees' },
    { id: 'speakers' as TabType, label: 'Speakers' },
    { id: 'sessions' as TabType, label: 'Sessions' },
    { id: 'analytics' as TabType, label: 'Analytics' },
  ];

  return (
    <div className="min-h-screen bg-gray-50">
      {/* Header */}
      <header className="bg-white shadow-sm border-b border-gray-200">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-4">
          <div className="flex justify-between items-center">
            <h1 className="text-2xl font-bold text-gray-900">Admin Dashboard</h1>
            <button
              onClick={onLogout}
              className="px-4 py-2 bg-red-600 text-white rounded-lg font-semibold hover:bg-red-700 transition-colors"
            >
              Logout
            </button>
          </div>
        </div>
      </header>

      {/* Tabs */}
      <div className="bg-white border-b border-gray-200">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="flex space-x-8 overflow-x-auto">
            {tabs.map((tab) => (
              <button
                key={tab.id}
                onClick={() => setActiveTab(tab.id)}
                className={`py-4 px-2 border-b-2 font-medium text-sm transition-colors ${
                  activeTab === tab.id
                    ? 'border-primary-600 text-primary-600'
                    : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
                }`}
              >
                {tab.label}
              </button>
            ))}
          </div>
        </div>
      </div>

      {/* Content */}
      <main className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        <motion.div
          key={activeTab}
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.3 }}
        >
          {activeTab === 'attendees' && <AttendeesList />}
          {activeTab === 'speakers' && <SpeakersManagement />}
          {activeTab === 'sessions' && <SessionsManagement />}
          {activeTab === 'analytics' && <Analytics />}
        </motion.div>
      </main>
    </div>
  );
};

export default AdminDashboard;

