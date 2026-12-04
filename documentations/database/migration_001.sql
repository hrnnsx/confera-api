-- WARNING: This schema is for context only and is not meant to be run.
-- Table order and constraints may not be valid for execution.

CREATE TABLE public.roles (
  id smallint GENERATED ALWAYS AS IDENTITY NOT NULL,
  name text NOT NULL UNIQUE CHECK (btrim(name) <> ''::text),
  description text,
  CONSTRAINT roles_pkey PRIMARY KEY (id)
);
CREATE TABLE public.categories (
  id bigint GENERATED ALWAYS AS IDENTITY NOT NULL,
  name text NOT NULL UNIQUE CHECK (btrim(name) <> ''::text),
  description text,
  created_at timestamp with time zone NOT NULL DEFAULT now(),
  CONSTRAINT categories_pkey PRIMARY KEY (id)
);
CREATE TABLE public.profiles (
  id uuid NOT NULL,
  role_id smallint NOT NULL,
  full_name text NOT NULL CHECK (btrim(full_name) <> ''::text),
  identity_number text UNIQUE,
  phone text,
  institution text,
  profile_photo text,
  created_at timestamp with time zone NOT NULL DEFAULT now(),
  updated_at timestamp with time zone NOT NULL DEFAULT now(),
  CONSTRAINT profiles_pkey PRIMARY KEY (id),
  CONSTRAINT profiles_id_fkey FOREIGN KEY (id) REFERENCES auth.users(id),
  CONSTRAINT profiles_role_id_fkey FOREIGN KEY (role_id) REFERENCES public.roles(id)
);
CREATE TABLE public.events (
  id bigint GENERATED ALWAYS AS IDENTITY NOT NULL,
  category_id bigint NOT NULL,
  title text NOT NULL CHECK (btrim(title) <> ''::text),
  theme text,
  description text,
  starts_at timestamp with time zone NOT NULL,
  ends_at timestamp with time zone NOT NULL,
  location text,
  registration_fee numeric NOT NULL DEFAULT 0 CHECK (registration_fee >= 0::numeric),
  capacity integer CHECK (capacity IS NULL OR capacity > 0),
  status text NOT NULL DEFAULT 'draft'::text CHECK (status = ANY (ARRAY['draft'::text, 'published'::text, 'cancelled'::text, 'completed'::text])),
  created_at timestamp with time zone NOT NULL DEFAULT now(),
  updated_at timestamp with time zone NOT NULL DEFAULT now(),
  created_by uuid NOT NULL,
  CONSTRAINT events_pkey PRIMARY KEY (id),
  CONSTRAINT events_category_id_fkey FOREIGN KEY (category_id) REFERENCES public.categories(id),
  CONSTRAINT events_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.profiles(id)
);
CREATE TABLE public.speakers (
  id bigint GENERATED ALWAYS AS IDENTITY NOT NULL,
  full_name text NOT NULL CHECK (btrim(full_name) <> ''::text),
  email text,
  photo text,
  institution text,
  position text,
  biography text,
  created_at timestamp with time zone NOT NULL DEFAULT now(),
  CONSTRAINT speakers_pkey PRIMARY KEY (id)
);
CREATE TABLE public.event_speakers (
  event_id bigint NOT NULL,
  speaker_id bigint NOT NULL,
  participation_role text NOT NULL DEFAULT 'speaker'::text CHECK (participation_role = ANY (ARRAY['speaker'::text, 'moderator'::text, 'keynote_speaker'::text, 'panelist'::text])),
  CONSTRAINT event_speakers_pkey PRIMARY KEY (event_id, speaker_id),
  CONSTRAINT event_speakers_event_id_fkey FOREIGN KEY (event_id) REFERENCES public.events(id),
  CONSTRAINT event_speakers_speaker_id_fkey FOREIGN KEY (speaker_id) REFERENCES public.speakers(id)
);
CREATE TABLE public.event_committees (
  event_id bigint NOT NULL,
  user_id uuid NOT NULL,
  position text NOT NULL DEFAULT 'collaborator'::text CHECK (btrim("position") <> ''::text),
  assigned_at timestamp with time zone NOT NULL DEFAULT now(),
  CONSTRAINT event_committees_pkey PRIMARY KEY (event_id, user_id),
  CONSTRAINT event_committees_event_id_fkey FOREIGN KEY (event_id) REFERENCES public.events(id),
  CONSTRAINT event_committees_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.profiles(id)
);
CREATE TABLE public.registrations (
  id bigint GENERATED ALWAYS AS IDENTITY NOT NULL,
  user_id uuid NOT NULL,
  event_id bigint NOT NULL,
  registration_code text NOT NULL UNIQUE,
  status text NOT NULL DEFAULT 'pending'::text CHECK (status = ANY (ARRAY['pending'::text, 'accepted'::text, 'rejected'::text, 'cancelled'::text])),
  registered_at timestamp with time zone NOT NULL DEFAULT now(),
  updated_at timestamp with time zone NOT NULL DEFAULT now(),
  CONSTRAINT registrations_pkey PRIMARY KEY (id),
  CONSTRAINT registrations_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.profiles(id),
  CONSTRAINT registrations_event_id_fkey FOREIGN KEY (event_id) REFERENCES public.events(id)
);
CREATE TABLE public.sessions (
  id bigint GENERATED ALWAYS AS IDENTITY NOT NULL,
  event_id bigint NOT NULL,
  speaker_id bigint,
  moderator_id bigint,
  title text NOT NULL CHECK (btrim(title) <> ''::text),
  description text,
  starts_at timestamp with time zone NOT NULL,
  ends_at timestamp with time zone NOT NULL,
  room text,
  CONSTRAINT sessions_pkey PRIMARY KEY (id),
  CONSTRAINT sessions_event_id_fkey FOREIGN KEY (event_id) REFERENCES public.events(id),
  CONSTRAINT sessions_speaker_id_fkey FOREIGN KEY (speaker_id) REFERENCES public.speakers(id),
  CONSTRAINT sessions_moderator_id_fkey FOREIGN KEY (moderator_id) REFERENCES public.speakers(id)
);
CREATE TABLE public.event_agendas (
  id bigint GENERATED ALWAYS AS IDENTITY NOT NULL,
  event_id bigint NOT NULL,
  session_id bigint,
  title text NOT NULL,
  description text,
  starts_at timestamp with time zone NOT NULL,
  ends_at timestamp with time zone NOT NULL,
  sequence_number integer NOT NULL CHECK (sequence_number > 0),
  CONSTRAINT event_agendas_pkey PRIMARY KEY (id),
  CONSTRAINT event_agendas_event_id_fkey FOREIGN KEY (event_id) REFERENCES public.events(id),
  CONSTRAINT event_agendas_session_id_fkey FOREIGN KEY (session_id) REFERENCES public.sessions(id)
);
CREATE TABLE public.papers (
  id bigint GENERATED ALWAYS AS IDENTITY NOT NULL,
  registration_id bigint NOT NULL UNIQUE,
  title text NOT NULL CHECK (btrim(title) <> ''::text),
  abstract text,
  file_path text NOT NULL,
  status text NOT NULL DEFAULT 'submitted'::text CHECK (status = ANY (ARRAY['submitted'::text, 'under_review'::text, 'accepted'::text, 'rejected'::text, 'revision_required'::text])),
  submitted_at timestamp with time zone NOT NULL DEFAULT now(),
  updated_at timestamp with time zone NOT NULL DEFAULT now(),
  CONSTRAINT papers_pkey PRIMARY KEY (id),
  CONSTRAINT papers_registration_id_fkey FOREIGN KEY (registration_id) REFERENCES public.registrations(id)
);
CREATE TABLE public.attendances (
  id bigint GENERATED ALWAYS AS IDENTITY NOT NULL,
  registration_id bigint NOT NULL UNIQUE,
  checked_in_at timestamp with time zone,
  status text NOT NULL DEFAULT 'absent'::text CHECK (status = ANY (ARRAY['present'::text, 'absent'::text, 'excused'::text])),
  CONSTRAINT attendances_pkey PRIMARY KEY (id),
  CONSTRAINT attendances_registration_id_fkey FOREIGN KEY (registration_id) REFERENCES public.registrations(id)
);
CREATE TABLE public.certificates (
  id bigint GENERATED ALWAYS AS IDENTITY NOT NULL,
  registration_id bigint NOT NULL UNIQUE,
  certificate_number text NOT NULL UNIQUE,
  file_path text NOT NULL,
  verification_code text NOT NULL UNIQUE,
  issued_at timestamp with time zone NOT NULL DEFAULT now(),
  CONSTRAINT certificates_pkey PRIMARY KEY (id),
  CONSTRAINT certificates_registration_id_fkey FOREIGN KEY (registration_id) REFERENCES public.registrations(id)
);
CREATE TABLE public.tickets (
  id bigint GENERATED ALWAYS AS IDENTITY NOT NULL,
  registration_id bigint NOT NULL UNIQUE,
  ticket_code text NOT NULL UNIQUE,
  qr_token text NOT NULL UNIQUE,
  issued_at timestamp with time zone NOT NULL DEFAULT now(),
  CONSTRAINT tickets_pkey PRIMARY KEY (id),
  CONSTRAINT tickets_registration_id_fkey FOREIGN KEY (registration_id) REFERENCES public.registrations(id)
);
CREATE TABLE public.reviews (
  id bigint GENERATED ALWAYS AS IDENTITY NOT NULL,
  registration_id bigint NOT NULL UNIQUE,
  rating smallint NOT NULL CHECK (rating >= 1 AND rating <= 5),
  comment text,
  created_at timestamp with time zone NOT NULL DEFAULT now(),
  updated_at timestamp with time zone NOT NULL DEFAULT now(),
  CONSTRAINT reviews_pkey PRIMARY KEY (id),
  CONSTRAINT reviews_registration_id_fkey FOREIGN KEY (registration_id) REFERENCES public.registrations(id)
);
CREATE TABLE public.event_documents (
  id bigint GENERATED ALWAYS AS IDENTITY NOT NULL,
  event_id bigint NOT NULL,
  uploaded_by uuid NOT NULL,
  title text NOT NULL CHECK (btrim(title) <> ''::text),
  description text,
  file_path text NOT NULL,
  created_at timestamp with time zone NOT NULL DEFAULT now(),
  CONSTRAINT event_documents_pkey PRIMARY KEY (id),
  CONSTRAINT event_documents_event_id_fkey FOREIGN KEY (event_id) REFERENCES public.events(id),
  CONSTRAINT event_documents_uploaded_by_fkey FOREIGN KEY (uploaded_by) REFERENCES public.profiles(id)
);