--
-- PostgreSQL database dump
--

\restrict 9hsa4medaUPeDglkQPKE72wLnnVtKAAHpugLuCax4bKQlvu2DQF0gVLLIMn0Ke2

-- Dumped from database version 18.4
-- Dumped by pg_dump version 18.4

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET transaction_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

--
-- Name: set_updated_at(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.set_updated_at() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$;


SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: aidatlar; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.aidatlar (
    id integer NOT NULL,
    daire_id integer NOT NULL,
    donem_ay integer NOT NULL,
    donem_yil integer NOT NULL,
    tutar numeric(10,2) NOT NULL,
    odendi_mi boolean DEFAULT false NOT NULL,
    odeme_tarihi timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT aidatlar_donem_ay_check CHECK (((donem_ay >= 1) AND (donem_ay <= 12)))
);


--
-- Name: aidatlar_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.aidatlar_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: aidatlar_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.aidatlar_id_seq OWNED BY public.aidatlar.id;


--
-- Name: daireler; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.daireler (
    id integer NOT NULL,
    daire_no character varying(10) NOT NULL,
    kat integer NOT NULL,
    metrekare integer
);


--
-- Name: daireler_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.daireler_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: daireler_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.daireler_id_seq OWNED BY public.daireler.id;


--
-- Name: kullanicilar; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.kullanicilar (
    id integer NOT NULL,
    ad_soyad character varying(100) NOT NULL,
    username character varying(50) NOT NULL,
    password_hash text NOT NULL,
    role character varying(20) NOT NULL,
    daire_id integer,
    CONSTRAINT kullanicilar_role_check CHECK (((role)::text = ANY ((ARRAY['yonetici'::character varying, 'sakin'::character varying])::text[])))
);


--
-- Name: kullanicilar_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.kullanicilar_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: kullanicilar_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.kullanicilar_id_seq OWNED BY public.kullanicilar.id;


--
-- Name: talep_yorumlari; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.talep_yorumlari (
    id integer NOT NULL,
    talep_id integer NOT NULL,
    kullanici_id integer NOT NULL,
    yorum text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: talep_yorumlari_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.talep_yorumlari_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: talep_yorumlari_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.talep_yorumlari_id_seq OWNED BY public.talep_yorumlari.id;


--
-- Name: talepler; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.talepler (
    id integer NOT NULL,
    daire_id integer NOT NULL,
    olusturan_kullanici_id integer NOT NULL,
    baslik character varying(200) NOT NULL,
    aciklama text NOT NULL,
    durum character varying(20) DEFAULT 'acik'::character varying NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT talepler_durum_check CHECK (((durum)::text = ANY ((ARRAY['acik'::character varying, 'islemde'::character varying, 'kapali'::character varying])::text[])))
);


--
-- Name: talepler_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.talepler_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: talepler_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.talepler_id_seq OWNED BY public.talepler.id;


--
-- Name: aidatlar id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.aidatlar ALTER COLUMN id SET DEFAULT nextval('public.aidatlar_id_seq'::regclass);


--
-- Name: daireler id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.daireler ALTER COLUMN id SET DEFAULT nextval('public.daireler_id_seq'::regclass);


--
-- Name: kullanicilar id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.kullanicilar ALTER COLUMN id SET DEFAULT nextval('public.kullanicilar_id_seq'::regclass);


--
-- Name: talep_yorumlari id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.talep_yorumlari ALTER COLUMN id SET DEFAULT nextval('public.talep_yorumlari_id_seq'::regclass);


--
-- Name: talepler id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.talepler ALTER COLUMN id SET DEFAULT nextval('public.talepler_id_seq'::regclass);


--
-- Name: aidatlar aidatlar_daire_id_donem_ay_donem_yil_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.aidatlar
    ADD CONSTRAINT aidatlar_daire_id_donem_ay_donem_yil_key UNIQUE (daire_id, donem_ay, donem_yil);


--
-- Name: aidatlar aidatlar_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.aidatlar
    ADD CONSTRAINT aidatlar_pkey PRIMARY KEY (id);


--
-- Name: daireler daireler_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.daireler
    ADD CONSTRAINT daireler_pkey PRIMARY KEY (id);


--
-- Name: kullanicilar kullanicilar_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.kullanicilar
    ADD CONSTRAINT kullanicilar_pkey PRIMARY KEY (id);


--
-- Name: kullanicilar kullanicilar_username_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.kullanicilar
    ADD CONSTRAINT kullanicilar_username_key UNIQUE (username);


--
-- Name: talep_yorumlari talep_yorumlari_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.talep_yorumlari
    ADD CONSTRAINT talep_yorumlari_pkey PRIMARY KEY (id);


--
-- Name: talepler talepler_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.talepler
    ADD CONSTRAINT talepler_pkey PRIMARY KEY (id);


--
-- Name: talepler talepler_updated_at; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER talepler_updated_at BEFORE UPDATE ON public.talepler FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();


--
-- Name: aidatlar aidatlar_daire_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.aidatlar
    ADD CONSTRAINT aidatlar_daire_id_fkey FOREIGN KEY (daire_id) REFERENCES public.daireler(id) ON DELETE CASCADE;


--
-- Name: kullanicilar kullanicilar_daire_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.kullanicilar
    ADD CONSTRAINT kullanicilar_daire_id_fkey FOREIGN KEY (daire_id) REFERENCES public.daireler(id) ON DELETE SET NULL;


--
-- Name: talep_yorumlari talep_yorumlari_kullanici_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.talep_yorumlari
    ADD CONSTRAINT talep_yorumlari_kullanici_id_fkey FOREIGN KEY (kullanici_id) REFERENCES public.kullanicilar(id) ON DELETE CASCADE;


--
-- Name: talep_yorumlari talep_yorumlari_talep_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.talep_yorumlari
    ADD CONSTRAINT talep_yorumlari_talep_id_fkey FOREIGN KEY (talep_id) REFERENCES public.talepler(id) ON DELETE CASCADE;


--
-- Name: talepler talepler_daire_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.talepler
    ADD CONSTRAINT talepler_daire_id_fkey FOREIGN KEY (daire_id) REFERENCES public.daireler(id) ON DELETE CASCADE;


--
-- Name: talepler talepler_olusturan_kullanici_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.talepler
    ADD CONSTRAINT talepler_olusturan_kullanici_id_fkey FOREIGN KEY (olusturan_kullanici_id) REFERENCES public.kullanicilar(id) ON DELETE CASCADE;


--
-- PostgreSQL database dump complete
--

\unrestrict 9hsa4medaUPeDglkQPKE72wLnnVtKAAHpugLuCax4bKQlvu2DQF0gVLLIMn0Ke2

