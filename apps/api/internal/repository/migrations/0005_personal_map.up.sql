-- Personal Map (PRD seção 3.2.6): música e banda/artista preferidos, ao lado do
-- hobby que já existia. Texto livre e opcional, como o hobby — o limite de 120
-- caracteres é aplicado no caso de uso, igual ao dele.
ALTER TABLE profiles
    ADD COLUMN favorite_song   text,
    ADD COLUMN favorite_artist text;
