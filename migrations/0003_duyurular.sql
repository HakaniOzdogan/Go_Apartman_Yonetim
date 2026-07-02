CREATE TABLE duyurular (
    id SERIAL PRIMARY KEY,
    baslik VARCHAR(200) NOT NULL,
    icerik TEXT NOT NULL,
    olusturan_kullanici_id INTEGER NOT NULL REFERENCES kullanicilar(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT now()
);
