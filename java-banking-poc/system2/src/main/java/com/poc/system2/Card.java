package com.poc.system2;

import jakarta.persistence.*;
import java.math.BigDecimal;

@Entity
@Table(name = "cards")
public class Card {
    @Id @GeneratedValue public Long id;
    @Column(unique = true, nullable = false) public String cardHash;  // HMAC lookup key
    @Column(nullable = false) public String cardEnc;                  // AES-GCM encrypted card number
    public String last4;
    @Column(nullable = false) public String pinSalt;
    @Column(nullable = false) public String pinHash;                  // SHA-256(salt + pin)
    @Column(precision = 19, scale = 2, nullable = false) public BigDecimal balance;
    public String owner;
}
