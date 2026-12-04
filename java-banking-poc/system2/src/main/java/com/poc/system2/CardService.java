package com.poc.system2;

import java.math.BigDecimal;
import java.math.RoundingMode;
import java.time.Instant;
import java.util.LinkedHashMap;
import java.util.Map;
import java.util.Optional;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

@Service
public class CardService {
    private final CardRepo cards;
    private final TxnRepo txns;
    private final Crypto crypto;

    public CardService(CardRepo cards, TxnRepo txns, Crypto crypto) {
        this.cards = cards; this.txns = txns; this.crypto = crypto;
    }
    
    @Transactional
    public Map<String, Object> process(String cardNo, String pin, BigDecimal amount, String type) {
        if (cardNo == null || pin == null || amount == null || type == null
                || !(type.equals("withdraw") || type.equals("topup"))) {
            return record(null, cardNo, type, amount, "DECLINED", "Invalid request");
        }

        amount = amount.setScale(2, RoundingMode.HALF_UP);

        if (amount.signum() <= 0) {
            return record(null, cardNo, type, amount, "DECLINED", "Amount must be greater than zero");
        }

        Optional<Card> found = cards.lockByCardHash(crypto.cardLookupHash(cardNo));

        if (found.isEmpty()) return record(null, cardNo, type, amount, "DECLINED", "Invalid card");
        Card c = found.get();
        if (!crypto.pinMatches(pin, c.pinSalt, c.pinHash))
            return record(c, cardNo, type, amount, "DECLINED", "Invalid PIN");

        if (type.equals("withdraw")) {
            if (c.balance.compareTo(amount) < 0)
                return record(c, cardNo, type, amount, "DECLINED", "Insufficient balance");
            c.balance = c.balance.subtract(amount);
        } else {
            c.balance = c.balance.add(amount);
        }
        cards.save(c);
        return record(c, cardNo, type, amount, "SUCCESS", null);
    }

    private Map<String, Object> record(Card c, String cardNo, String type, BigDecimal amount,
                                       String status, String reason) {
        Txn t = new Txn();
        t.timestamp = Instant.now();
        t.cardLast4 = c != null ? c.last4 : (cardNo != null && cardNo.length() >= 4
                ? cardNo.substring(cardNo.length() - 4) : "N/A");
        t.type = type; t.amount = amount; t.status = status; t.reason = reason;
        t.owner = c != null ? c.owner : null;
        t.balanceAfter = c != null ? c.balance : null;
        txns.save(t);

        Map<String, Object> out = new LinkedHashMap<>();
        out.put("status", status);
        if (reason != null) out.put("reason", reason);
        out.put("transactionId", t.id);
        if (status.equals("SUCCESS")) out.put("balance", c.balance);
        return out;
    }
}
