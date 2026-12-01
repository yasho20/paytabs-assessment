package com.poc.system2;

import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import org.springframework.security.core.Authentication;
import org.springframework.web.bind.annotation.*;

@RestController
@RequestMapping("/api")
public class ApiController {
    private final CardRepo cards;
    private final TxnRepo txns;

    public ApiController(CardRepo cards, TxnRepo txns) { this.cards = cards; this.txns = txns; }

    /** Logged-in user's profile. Customers also get their balance and own transactions. */
    @GetMapping("/me")
    public Map<String, Object> me(Authentication auth) {
        boolean admin = auth.getAuthorities().stream().anyMatch(a -> a.getAuthority().equals("ROLE_ADMIN"));
        Map<String, Object> out = new LinkedHashMap<>();
        out.put("username", auth.getName());
        out.put("role", admin ? "ADMIN" : "CUSTOMER");
        if (!admin) {
            cards.findByOwner(auth.getName()).ifPresent(c -> {
                out.put("cardLast4", c.last4);
                out.put("balance", c.balance);
            });
            out.put("transactions", txns.findByOwnerOrderByTimestampDesc(auth.getName()));
        }
        return out;
    }

    @GetMapping("/admin/transactions")
    public List<Txn> all() { return txns.findAllByOrderByTimestampDesc(); }
}
