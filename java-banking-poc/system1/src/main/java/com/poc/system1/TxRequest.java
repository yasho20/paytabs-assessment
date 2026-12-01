package com.poc.system1;

import com.fasterxml.jackson.annotation.JsonProperty;
import java.math.BigDecimal;

public record TxRequest(
        @JsonProperty("card_number") String cardNumber,
        String pin,
        BigDecimal amount,
        String type) {}
