-- База даних інформаційної системи з продажу авіаквитків
DROP DATABASE IF EXISTS airline;
CREATE DATABASE airline CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE airline;

CREATE TABLE airports (
    id      INT AUTO_INCREMENT PRIMARY KEY,
    code    CHAR(3)      NOT NULL UNIQUE,
    city    VARCHAR(50)  NOT NULL,
    country VARCHAR(50)  NOT NULL
);

CREATE TABLE aircraft (
    id    INT AUTO_INCREMENT PRIMARY KEY,
    model VARCHAR(50) NOT NULL,
    seats INT         NOT NULL CHECK (seats > 0)
);

CREATE TABLE flights (
    id           INT AUTO_INCREMENT PRIMARY KEY,
    flight_no    VARCHAR(10)   NOT NULL,
    from_airport INT           NOT NULL,
    to_airport   INT           NOT NULL,
    aircraft_id  INT           NOT NULL,
    departure    DATETIME      NOT NULL,
    base_price   DECIMAL(10,2) NOT NULL,
    FOREIGN KEY (from_airport) REFERENCES airports(id),
    FOREIGN KEY (to_airport)   REFERENCES airports(id),
    FOREIGN KEY (aircraft_id)  REFERENCES aircraft(id)
);

CREATE TABLE passengers (
    id        INT AUTO_INCREMENT PRIMARY KEY,
    full_name VARCHAR(100) NOT NULL,
    passport  VARCHAR(20)  NOT NULL UNIQUE,
    phone     VARCHAR(20)
);

CREATE TABLE tickets (
    id           INT AUTO_INCREMENT PRIMARY KEY,
    flight_id    INT           NOT NULL,
    passenger_id INT           NOT NULL,
    seat         VARCHAR(4)    NOT NULL,
    class        VARCHAR(10)   NOT NULL DEFAULT 'економ',
    price        DECIMAL(10,2) NOT NULL,
    sold_at      DATE          NOT NULL,
    UNIQUE (flight_id, seat),
    FOREIGN KEY (flight_id)    REFERENCES flights(id) ON DELETE CASCADE,
    FOREIGN KEY (passenger_id) REFERENCES passengers(id) ON DELETE CASCADE
);

INSERT INTO airports (code, city, country) VALUES
('KBP', 'Київ', 'Україна'),
('LWO', 'Львів', 'Україна'),
('WAW', 'Варшава', 'Польща'),
('VIE', 'Відень', 'Австрія'),
('BER', 'Берлін', 'Німеччина'),
('PRG', 'Прага', 'Чехія');

INSERT INTO aircraft (model, seats) VALUES
('Boeing 737-800', 186),
('Embraer 190', 100),
('ATR 72', 70),
('Airbus A320', 180);

INSERT INTO flights (flight_no, from_airport, to_airport, aircraft_id, departure, base_price) VALUES
('PS101', 1, 3, 1, '2026-12-20 08:30:00', 3200.00),
('PS205', 2, 4, 2, '2026-12-21 12:15:00', 4100.00),
('PS310', 1, 5, 4, '2026-12-22 06:50:00', 5200.00),
('LO752', 3, 2, 3, '2026-12-22 18:40:00', 2700.00),
('PS117', 1, 6, 2, '2026-12-24 10:05:00', 4500.00),
('OS662', 4, 1, 1, '2026-12-27 14:20:00', 4800.00);

INSERT INTO passengers (full_name, passport, phone) VALUES
('Кравченко Олена Петрівна', 'FA123456', '+380501112233'),
('Бойко Сергій Іванович', 'FB654321', '+380671234567'),
('Лисенко Марія Андріївна', 'FC111222', '+380931112244'),
('Руденко Віктор Олегович', 'FD333444', '+380661234000'),
('Савченко Ірина Миколаївна', 'FE555666', '+380509876543'),
('Ковальчук Дмитро Юрійович', 'FF777888', '+380687776655'),
('Поліщук Анна Сергіївна', 'FG999000', '+380631231231');

INSERT INTO tickets (flight_id, passenger_id, seat, class, price, sold_at) VALUES
(1, 1, '12A', 'економ', 3200.00, '2026-11-02'),
(1, 2, '12B', 'економ', 3200.00, '2026-11-03'),
(1, 5, '2C',  'бізнес', 6400.00, '2026-11-10'),
(1, 6, '14F', 'економ', 3200.00, '2026-12-01'),
(2, 3, '5A',  'економ', 4100.00, '2026-11-15'),
(3, 1, '1A',  'бізнес', 10400.00, '2026-11-20'),
(3, 4, '20D', 'економ', 5200.00, '2026-12-02'),
(3, 7, '20E', 'економ', 5200.00, '2026-12-02'),
(3, 2, '21A', 'економ', 5200.00, '2026-12-05'),
(3, 3, '21B', 'економ', 5200.00, '2026-12-05'),
(4, 6, '7C',  'економ', 2700.00, '2026-12-07'),
(5, 5, '3A',  'економ', 4500.00, '2026-12-09'),
(5, 4, '3B',  'економ', 4500.00, '2026-12-09'),
(6, 1, '10A', 'економ', 4800.00, '2026-12-11'),
(6, 7, '1B',  'бізнес', 9600.00, '2026-12-12');
