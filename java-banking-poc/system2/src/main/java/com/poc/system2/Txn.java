package com.poc.system2;

import jakarta.persistence.*;
import java.math.BigDecimal;
import java.time.Instant;

@Entity
@Table(name = "txns")
public class Txn {
    @Id @GeneratedValue public Long id;
    public Instant timestamp;
    public String cardLast4;   // never the full number
    public String type;
    @Column(precision = 19, scale = 2) public BigDecimal amount;
    public String status;      // SUCCESS or DECLINED
    public String reason;
    public String owner;
    @Column(precision = 19, scale = 2) public BigDecimal balanceAfter;
}
