import { useEffect, useState } from 'react';
import { motion } from 'framer-motion';
import { api, Session, Speaker } from '../services/api';

const SessionsSpeakers = () => {
  const [sessions, setSessions] = useState<Session[]>([]);
  const [speakers, setSpeakers] = useState<Speaker[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    const fetchData = async () => {
      try {
        const [sessionsData, speakersData] = await Promise.all([
          api.getSessions(),
          api.getSpeakers(),
        ]);
        setSessions(sessionsData);
        setSpeakers(speakersData);
      } catch (error) {
        console.error('Error fetching sessions and speakers:', error);
      } finally {
        setLoading(false);
      }
    };

    fetchData();
  }, []);

  const getSpeakerById = (speakerId: string) => {
    return speakers.find((s) => s.id === speakerId);
  };

  if (loading) {
    return (
      <section id="sessions" className="py-20 bg-white">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="text-center">Loading sessions...</div>
        </div>
      </section>
    );
  }

  return (
    <section id="sessions" className="py-20 bg-white">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <motion.div
          initial={{ opacity: 0, y: 20 }}
          whileInView={{ opacity: 1, y: 0 }}
          viewport={{ once: true }}
          transition={{ duration: 0.6 }}
          className="text-center mb-16"
        >
          <h2 className="text-4xl md:text-5xl font-bold text-gray-900 mb-4">
            Sessions & Speakers
          </h2>
          <p className="text-xl text-gray-600 max-w-2xl mx-auto">
            Explore our curated sessions featuring industry-leading experts
          </p>
        </motion.div>

        {sessions.length === 0 ? (
          <div className="text-center text-gray-500 py-12">
            No sessions available at the moment. Check back soon!
          </div>
        ) : (
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-8">
            {sessions.map((session, index) => (
              <motion.div
                key={session.id}
                initial={{ opacity: 0, y: 30 }}
                whileInView={{ opacity: 1, y: 0 }}
                viewport={{ once: true }}
                transition={{ duration: 0.5, delay: index * 0.1 }}
                whileHover={{ y: -5 }}
                className="bg-white rounded-xl shadow-lg hover:shadow-2xl transition-shadow duration-300 overflow-hidden border border-gray-100"
              >
                <div className="p-6">
                  <div className="text-primary-600 text-sm font-semibold mb-2">
                    {session.time}
                  </div>
                  <h3 className="text-2xl font-bold text-gray-900 mb-3">
                    {session.title}
                  </h3>
                  <p className="text-gray-600 mb-4 line-clamp-3">
                    {session.description}
                  </p>
                  
                  {session.speakerIds && session.speakerIds.length > 0 && (
                    <div className="mt-4 pt-4 border-t border-gray-200">
                      <div className="flex flex-wrap gap-2">
                        {session.speakerIds.map((speakerId) => {
                          const speaker = getSpeakerById(speakerId);
                          if (!speaker) return null;
                          return (
                            <div
                              key={speakerId}
                              className="flex items-center gap-2 bg-primary-50 rounded-full px-3 py-1"
                            >
                              {speaker.photoUrl && (
                                <img
                                  src={speaker.photoUrl}
                                  alt={speaker.name}
                                  className="w-6 h-6 rounded-full object-cover"
                                />
                              )}
                              <span className="text-sm font-medium text-primary-700">
                                {speaker.name}
                              </span>
                            </div>
                          );
                        })}
                      </div>
                    </div>
                  )}
                </div>
              </motion.div>
            ))}
          </div>
        )}
      </div>
    </section>
  );
};

export default SessionsSpeakers;

