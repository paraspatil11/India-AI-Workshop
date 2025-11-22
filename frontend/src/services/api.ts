import axios from 'axios';

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080/api';

const apiClient = axios.create({
  baseURL: API_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Request interceptor to add auth token
apiClient.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('adminToken');
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => {
    return Promise.reject(error);
  }
);

export interface Attendee {
  id: string;
  name: string;
  email: string;
  designation: string;
  registeredAt: string;
}

export interface Speaker {
  id: string;
  name: string;
  bio: string;
  photoUrl: string;
  sessionIds: string[];
}

export interface Session {
  id: string;
  title: string;
  description: string;
  time: string;
  speakerIds: string[];
}

export interface RegistrationRequest {
  name: string;
  email: string;
  designation: string;
}

export interface AttendeeStats {
  designation: string;
  count: number;
}

export const api = {
  // Attendee APIs
  registerAttendee: async (data: RegistrationRequest) => {
    const response = await apiClient.post('/attendees', data);
    return response.data;
  },

  getAttendeeCount: async (): Promise<number> => {
    const response = await apiClient.get('/attendees/count');
    return response.data.data.count;
  },

  getAllAttendees: async (): Promise<Attendee[]> => {
    const response = await apiClient.get('/attendees');
    return response.data.data;
  },

  deleteAttendee: async (id: string) => {
    const response = await apiClient.delete(`/attendees?id=${id}`);
    return response.data;
  },

  getAttendeeStats: async (): Promise<AttendeeStats[]> => {
    const response = await apiClient.get('/attendees/stats');
    return response.data.data;
  },

  // Speaker APIs
  getSpeakers: async (): Promise<Speaker[]> => {
    const response = await apiClient.get('/speakers');
    return response.data.data;
  },

  createSpeaker: async (speaker: Omit<Speaker, 'id'>) => {
    const response = await apiClient.post('/speakers', speaker);
    return response.data;
  },

  updateSpeaker: async (id: string, speaker: Omit<Speaker, 'id'>) => {
    const response = await apiClient.put(`/speakers?id=${id}`, speaker);
    return response.data;
  },

  deleteSpeaker: async (id: string) => {
    const response = await apiClient.delete(`/speakers?id=${id}`);
    return response.data;
  },

  // Session APIs
  getSessions: async (): Promise<Session[]> => {
    const response = await apiClient.get('/sessions');
    return response.data.data;
  },

  createSession: async (session: Omit<Session, 'id'>) => {
    const response = await apiClient.post('/sessions', session);
    return response.data;
  },

  updateSession: async (id: string, session: Omit<Session, 'id'>) => {
    const response = await apiClient.put(`/sessions?id=${id}`, session);
    return response.data;
  },

  deleteSession: async (id: string) => {
    const response = await apiClient.delete(`/sessions?id=${id}`);
    return response.data;
  },

  // Admin APIs
  adminAuth: async (password: string) => {
    const response = await apiClient.post('/admin/auth', { password });
    return response.data;
  },
};

