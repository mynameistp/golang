// SPDX-License-Identifier: UNLICENSED
pragma solidity ^0.8.13;

import {Test} from "forge-std/Test.sol";
import {Counter} from "../src/Counter.sol";

contract CounterTest is Test {
    Counter public counter;

    uint256 constant MAX = 1000;

    function setUp() public {
        counter = new Counter(0, MAX);
    }

    /* ---------------- 初始状态 ---------------- */

    function test_InitialState() public view {
        assertEq(counter.number(), 0);
        assertEq(counter.maxNumber(), MAX);
    }

    function test_ConstructorSetsInitialValue() public {
        Counter c = new Counter(42, MAX);
        assertEq(c.number(), 42);
    }

    function test_ConstructorRevertWhenInitialExceedsMax() public {
        vm.expectRevert("initialValue exceeds maxValue");
        new Counter(MAX + 1, MAX);
    }

    /* ---------------- increment ---------------- */

    function test_Increment() public {
        counter.increment();
        assertEq(counter.number(), 1);
    }

    function test_IncrementMultipleTimes() public {
        for (uint256 i = 0; i < 10; i++) {
            counter.increment();
        }
        assertEq(counter.number(), 10);
    }

    function test_IncrementEmitsEvent() public {
        vm.expectEmit(true, false, false, true);
        emit Counter.NumberIncremented(1, 1);
        counter.increment();
    }

    function test_IncrementRevertsWhenExceedsMax() public {
        counter.setNumber(MAX);
        vm.expectRevert(abi.encodeWithSelector(Counter.CounterOverflow.selector, MAX, MAX));
        counter.increment();
    }

    /* ---------------- incrementBy ---------------- */

    function test_IncrementBy() public {
        counter.incrementBy(5);
        assertEq(counter.number(), 5);
    }

    function test_IncrementByRevertsOnZero() public {
        vm.expectRevert("amount must be greater than 0");
        counter.incrementBy(0);
    }

    function test_IncrementByRevertsWhenExceedsMax() public {
        vm.expectRevert(abi.encodeWithSelector(Counter.CounterOverflow.selector, 0, MAX));
        counter.incrementBy(MAX + 1);
    }

    /* ---------------- decrement ---------------- */

    function test_Decrement() public {
        counter.setNumber(5);
        counter.decrement();
        assertEq(counter.number(), 4);
    }

    function test_DecrementEmitsEvent() public {
        counter.setNumber(5);
        vm.expectEmit(true, false, false, true);
        emit Counter.NumberDecremented(4, 1);
        counter.decrement();
    }

    function test_DecrementRevertsAtZero() public {
        vm.expectRevert(Counter.CounterUnderflow.selector);
        counter.decrement();
    }

    /* ---------------- setNumber / reset ---------------- */

    function test_SetNumber() public {
        counter.setNumber(123);
        assertEq(counter.number(), 123);
    }

    function test_SetNumberRevertsWhenExceedsMax() public {
        vm.expectRevert("newNumber exceeds maxNumber");
        counter.setNumber(MAX + 1);
    }

    function test_Reset() public {
        counter.setNumber(99);
        counter.reset();
        assertEq(counter.number(), 0);
    }

    function test_ResetEmitsEvent() public {
        vm.expectEmit(true, false, false, true);
        emit Counter.NumberReset();
        counter.reset();
    }

    /* ---------------- fuzz ---------------- */

    function testFuzz_SetNumber(uint256 x) public {
        x = bound(x, 0, MAX);
        counter.setNumber(x);
        assertEq(counter.number(), x);
    }

    function testFuzz_Increment(uint256 x) public {
        // 上限是 MAX，x 必须留出一次 increment 的空间，否则会触发 CounterOverflow
        x = bound(x, 0, MAX - 1);
        counter.setNumber(x);
        counter.increment();
        assertEq(counter.number(), x + 1);
    }

    function testFuzz_IncrementBy(uint256 x) public {
        x = bound(x, 1, MAX);
        counter.setNumber(0);
        counter.incrementBy(x);
        assertEq(counter.number(), x);
    }

    function testFuzz_Decrement(uint256 x) public {
        x = bound(x, 1, MAX);
        counter.setNumber(x);
        counter.decrement();
        assertEq(counter.number(), x - 1);
    }
}
