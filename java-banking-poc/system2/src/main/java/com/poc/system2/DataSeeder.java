package com.poc.system2;

import java.math.BigDecimal;
import org.springframework.boot.CommandLineRunner;
import org.springframework.security.crypto.password.PasswordEncoder;
import org.springframework.stereotype.Component;

/** Demo data: 1 admin, 2 customers with cards. PINs are stored only as salted SHA-256. */
@Component
public class DataSeeder implements CommandLineRunner {
    private final AppUserRepo users;
    private final CardRepo cards;
    private final Crypto crypto;
    private final PasswordEncoder enc;

    public DataSeeder(AppUserRepo users, CardRepo cards, Crypto crypto, PasswordEncoder enc) {
        this.users = users; this.cards = cards; this.crypto = crypto; this.enc = enc;
    }

    @Override
    public void run(String... args) {
        users.save(new AppUser("admin", enc.encode("admin123"), "ADMIN"));
        users.save(new AppUser("alice", enc.encode("alice123"), "CUSTOMER"));
        users.save(new AppUser("bob", enc.encode("bob123"), "CUSTOMER"));
        card("4111111111111111", "1234", "1000.00", "alice");
        card("4222222222222222", "4321", "500.00", "bob");
    }

    private void card(String number, String pin, String balance, String owner) {
        Card c = new Card();
        c.cardHash = crypto.cardLookupHash(number);
        c.cardEnc = crypto.encrypt(number);
        c.last4 = number.substring(number.length() - 4);
        c.pinSalt = crypto.newSalt();
        c.pinHash = crypto.hashPin(pin, c.pinSalt);
        c.balance = new BigDecimal(balance);
        c.owner = owner;
        cards.save(c);
    }
}
