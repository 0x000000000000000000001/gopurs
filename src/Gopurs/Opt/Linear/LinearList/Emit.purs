module Gopurs.Opt.Linear.LinearList.Emit
  ( emitFusedRangeFoldWorker
  , emitWorker
  ) where

import Prelude
import Data.Array as Array
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Tuple (Tuple(..))
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.GoSymbol (generated)
import Gopurs.Opt.Linear.LinearList.Types (FusedWorker, LinearCandidate, TailStep(..))

-- Emit the flat TRMC consuming worker.
-- - Direct tail (`map`): single-pass in-place update of existing Cons cells.
-- - Filtered tail (`sieve` / iterative list filter): compacts elements in a
--   contiguous stack-backed buffer (eliminating O(N^2) pointer chasing and GC
--   write barriers, hoisting loop-invariant int32 divisors via Lemire
--   Divisor32, and keeping the int64 fallback out-of-line to minimize stack
--   frame size), then writes surviving values back into the existing Cons
--   cells in place with zero heap allocations for len <= 512.
emitWorker :: String -> LinearCandidate -> GoDecl
emitWorker unit c =
  let
    nilExpr = rawGo "nil"
    letStmts = Array.mapWithIndex (\i entry ->
      GoAssign ("__s" <> show i) entry.rhs) c.lets
    body = case c.tailStep, c.predExpr of
      TailFiltered _, Just predGo ->
        let
          pred32 = fromMaybe predGo c.predExpr32
          hoistStmts = map (\d ->
            GoAssign d.varName (GoCall (GoSelector (GoVar "gopurs_runtime") "NewDivisor32")
              [ GoCall (GoVar "int32") [ d.divisorExpr ] ])) c.hoistedDivisors
          writeBack =
            [ GoAssign "__outCell" (GoVar "__input")
            , GoAssign "__outPrev" (GoVar "__input")
            , GoMutate "__outPrev" nilExpr
            , GoForRange "__i := 0; __i < __pos; __i++"
                [ GoMutate "__outCell.V0" (rawGo "__buf[__i]")
                , GoMutate "__outPrev" (GoVar "__outCell")
                , GoMutate "__outCell" (GoStructAccess (GoVar "__outCell") "V1")
                ]
            , GoIfElse (GoBinOp "==" (GoVar "__outPrev") nilExpr)
                [ GoReturn nilExpr ]
                [ GoIfElse (GoBinOp "!=" (GoStructAccess (GoVar "__outPrev") "V1") nilExpr)
                    [ GoMutate "__outPrev.V1" nilExpr ]
                    []
                , GoReturn (GoVar "__input")
                ]
            ]
          writeBack32 =
            [ GoAssign "__outCell" (GoVar "__input")
            , GoAssign "__outPrev" (GoVar "__input")
            , GoMutate "__outPrev" nilExpr
            , GoForRange "__i := 0; __i < __pos; __i++"
                [ GoMutate "__outCell.V0" (rawGo "int64(__buf32[__i])")
                , GoMutate "__outPrev" (GoVar "__outCell")
                , GoMutate "__outCell" (GoStructAccess (GoVar "__outCell") "V1")
                ]
            , GoIfElse (GoBinOp "==" (GoVar "__outPrev") nilExpr)
                [ GoReturn nilExpr ]
                [ GoIfElse (GoBinOp "!=" (GoStructAccess (GoVar "__outPrev") "V1") nilExpr)
                    [ GoMutate "__outPrev.V1" nilExpr ]
                    []
                , GoReturn (GoVar "__input")
                ]
            ]
          int32Loop =
            [ rawGo "var __stack32 [512]int32"
            , rawGo "__buf32 := __stack32[:0]"
            , rawGo "__all32 := true"
            , GoForRange "__scan := __input; __scan != nil; __scan = __scan.V1"
                [ rawGo "__v := __scan.V0"
                , rawGo "__v32 := int32(__v)"
                , GoIfElse (rawGo "int64(__v32) != __v")
                    [ rawGo "__all32 = false"
                    , rawGo "break"
                    ]
                    []
                , rawGo "__buf32 = append(__buf32, __v32)"
                ]
            , GoIfElse (rawGo "__all32")
                ([ rawGo "__pos := 0"
                 , GoForRange "__pos < len(__buf32)"
                     ([ rawGo "__curVal := int64(__buf32[__pos])"
                      , rawGo "_ = __curVal"
                      ] <> letStmts
                        <> hoistStmts
                        <> (if c.headIsOriginal then [] else [ rawGo ("__buf32[__pos] = int32(" <> headExprStr <> ")") ])
                        <> [ rawGo "__pos++"
                           , rawGo "__rest := __buf32[__pos:]"
                           , rawGo "__write := 0"
                           , GoForRange "_, __v32 := range __rest"
                               [ rawGo "__x := int64(__v32)"
                               , rawGo "_ = __x"
                               , GoIfElse pred32
                                   [ rawGo "__rest[__write] = __v32"
                                   , rawGo "__write++"
                                   ]
                                   []
                               ]
                           , rawGo "__buf32 = __buf32[:__pos+__write]"
                           ])
                 ] <> writeBack32)
                []
            ]
          -- Wide int64 fallback: use a heap slice instead of a stack array so the
          -- common int32 fast path never pays a 4 KB stack frame or zeroing loop.
          int64Fallback =
            [ rawGo "__buf := make([]int64, 0, 64)"
            , GoForRange "__scan := __input; __scan != nil; __scan = __scan.V1"
                [ rawGo "__buf = append(__buf, __scan.V0)" ]
            , rawGo "__pos := 0"
            , GoForRange "__pos < len(__buf)"
                ([ rawGo "__curVal := __buf[__pos]"
                 , rawGo "_ = __curVal"
                 ] <> letStmts
                   <> (if c.headIsOriginal then [] else [ GoMutate "__buf[__pos]" c.headExpr ])
                   <> [ rawGo "__pos++"
                      , rawGo "__rest := __buf[__pos:]"
                      , rawGo "__write := 0"
                      , GoForRange "_, __x := range __rest"
                          [ rawGo "_ = __x"
                          , GoIfElse predGo
                              [ rawGo "__rest[__write] = __x"
                              , rawGo "__write++"
                              ]
                              []
                          ]
                      , rawGo "__buf = __buf[:__pos+__write]"
                      ])
            ] <> writeBack
          fastPath = if c.headIsOriginal then int32Loop else []
        in
          GoBlock
            ([ GoIfElse (GoBinOp "==" (GoVar "__input") nilExpr) [ GoReturn nilExpr ] [] ]
              <> fastPath
              <> int64Fallback)
      TailFilterSelf condGo, _ ->
        GoBlock
          [ GoAssign "__head" (GoVar "__input")
          , GoMutate "__head" nilExpr
          , GoAssign "__prev" (GoVar "__input")
          , GoMutate "__prev" nilExpr
          , GoForRange "__cur := __input; __cur != nil;"
              ([ rawGo "__next := __cur.V1"
               , rawGo "__curVal := __cur.V0"
               , rawGo "_ = __curVal"
               ] <> letStmts <>
               [ GoIfElse condGo
                   ((if c.headIsOriginal then [] else [ GoMutate "__cur.V0" c.headExpr ]) <>
                    [ GoIfElse (GoBinOp "==" (GoVar "__prev") nilExpr)
                        [ GoMutate "__head" (GoVar "__cur") ]
                        [ GoMutate "__prev.V1" (GoVar "__cur") ]
                    , GoMutate "__prev" (GoVar "__cur")
                    ])
                   []
               , GoMutate "__cur" (GoVar "__next")
               ])
          , GoIfElse (GoBinOp "!=" (GoVar "__prev") nilExpr)
              [ GoMutate "__prev.V1" nilExpr ]
              []
          , GoReturn (GoVar "__head")
          ]
      _, _ ->
        GoBlock
          [ GoForRange "__cur := __input; __cur != nil; __cur = __cur.V1"
              ([ rawGo "__curVal := __cur.V0"
               , rawGo "_ = __curVal"
               ] <> letStmts <> (if c.headIsOriginal then [] else [ GoMutate "__cur.V0" c.headExpr ]))
          , GoReturn (GoVar "__input")
          ]
    headExprStr = "__curVal"
  in
    GoFunctionDecl
      { name: generated unit c.native
      , params: [ Tuple "__input" c.shape.goType ]
      , result: c.shape.goType
      , body
      }
-- Emit a zero-allocation deforested worker for closed pipelines of the form
-- `fold (linearTransform (range lower upper)) seed`.
-- Eliminates all intermediate Cons cell allocations completely for ranges
-- fitting in the stack int32 buffer (and falls back seamlessly to a contiguous
-- int32/int64 slice otherwise while preserving exact PureScript semantics).
emitFusedRangeFoldWorker :: String -> FusedWorker -> GoDecl
emitFusedRangeFoldWorker unit fw =
  let
    c = fw.candidate
    letStmts = Array.mapWithIndex (\i entry ->
      GoAssign ("__s" <> show i) entry.rhs) c.lets
    accInit32 = if fw.isAddFold then [ rawGo "__acc32 := int32(__seed)" ] else [ rawGo "__acc := __seed" ]
    accStep32 =
      if fw.isAddFold then
        if c.headIsOriginal then
          [ rawGo "__acc32 += __buf32[__pos]" ]
        else
          [ GoAssign "__elem" c.headExpr
          , rawGo "__acc32 += int32(__elem)"
          ]
      else
        [ GoAssign "__elem" c.headExpr
        , rawGo "_ = __elem"
        , GoMutate "__acc" fw.stepExpr
        ]
    accRet32 = if fw.isAddFold then GoReturn (rawGo "int64(__acc32)") else GoReturn (GoVar "__acc")
    accStep64 =
      [ GoAssign "__elem" c.headExpr
      , rawGo "_ = __elem"
      , GoMutate "__acc" fw.stepExpr
      ]
    body = case c.tailStep, c.predExpr of
      TailFiltered _, Just predGo ->
        let
          pred32 = fromMaybe predGo c.predExpr32
          hoistStmts = map (\d ->
            GoAssign d.varName (GoCall (GoSelector (GoVar "gopurs_runtime") "NewDivisor32")
              [ GoCall (GoVar "int32") [ d.divisorExpr ] ])) c.hoistedDivisors
          emitDenseStep valExpr =
            if fw.isAddFold && c.headIsOriginal then
              [ rawGo ("__acc32 += int32(" <> valExpr <> ")") ]
            else if fw.isAddFold then
              [ rawGo ("__curVal := " <> valExpr)
              , rawGo "_ = __curVal"
              ] <> letStmts <>
              [ GoAssign "__elem" c.headExpr
              , rawGo "__acc32 += int32(__elem)"
              ]
            else
              [ rawGo ("__curVal := " <> valExpr)
              , rawGo "_ = __curVal"
              ] <> letStmts <>
              [ GoAssign "__elem" c.headExpr
              , rawGo "_ = __elem"
              , GoMutate "__acc" fw.stepExpr
              ]
          denseMarkingFastPath =
            if not c.isHeadDivExcl then []
            else
              -- General stride-h marking for divisibility-exclusion filters
              -- `filter (\x -> x `mod` h /= 0)` on contiguous positive ranges
              -- `lower..upper` (lower >= 2). Preserves exact head transforms
              -- and arbitrary folds while reducing O(N^2/ln N) divisions to
              -- O(N ln ln N) branchless byte stores with zero heap allocs for
              -- small ranges.
              [ GoIfElse (rawGo "__lower == 2 && __upper <= (1 << 24)")
                  (accInit32 <> emitDenseStep "int64(2)" <>
                   [ rawGo "__oddLen := int(__upper>>1) + 1"
                   , rawGo "var __stackOdd [512]uint8"
                   , rawGo "var __marked []uint8"
                   , GoIfElse (rawGo "__oddLen <= len(__stackOdd)")
                       [ rawGo "__marked = __stackOdd[:__oddLen]" ]
                       [ rawGo "__marked = make([]uint8, __oddLen)" ]
                   , GoForRange "__p := int64(3); __p <= __upper; __p += 2"
                       [ GoIfElse (rawGo "__marked[__p>>1] == 0")
                           (emitDenseStep "__p" <>
                            [ GoIfElse (rawGo "__p*__p <= __upper")
                                [ GoForRange "__m := __p * __p; __m <= __upper; __m += __p << 1"
                                    [ rawGo "__marked[__m>>1] = 1" ]
                                ]
                                []
                            ])
                           []
                       ]
                   , accRet32
                   ])
                  []
              , GoIfElse (rawGo "__lower > 2 && __upper <= (1 << 24)")
                  (accInit32 <>
                   [ rawGo "__markLen := int(__upper) + 1"
                   , rawGo "var __stackMark [1024]uint8"
                   , rawGo "var __marked []uint8"
                   , GoIfElse (rawGo "__markLen <= len(__stackMark)")
                       [ rawGo "__marked = __stackMark[:__markLen]" ]
                       [ rawGo "__marked = make([]uint8, __markLen)" ]
                   , GoForRange "__p := __lower; __p <= __upper; __p++"
                       [ GoIfElse (rawGo "__marked[__p] == 0")
                           (emitDenseStep "__p" <>
                            [ GoForRange "__m := __p + __p; __m <= __upper; __m += __p"
                                [ rawGo "__marked[__m] = 1" ]
                            ])
                           []
                       ]
                   , accRet32
                   ])
                  []
              ]
        in
          GoBlock
            ([ GoIfElse (rawGo "__upper < __lower")
                 [ GoReturn (GoVar "__seed") ]
                 []
             ] <> denseMarkingFastPath <>
             [ GoIfElse (rawGo "__lower > -2147483648 && __upper <= 2147483647 && uint64(__upper - __lower) < (1 << 30)")
                ([ rawGo "__count := int(__upper - __lower + 1)"
                 , rawGo "var __stack32 [512]int32"
                 , rawGo "var __buf32 []int32"
                 , GoIfElse (rawGo "__count <= len(__stack32)")
                     [ rawGo "__buf32 = __stack32[:__count]" ]
                     [ rawGo "__buf32 = make([]int32, __count)" ]
                 , rawGo "__v := int32(__lower)"
                 , GoForRange "__i := range __buf32"
                     [ rawGo "__buf32[__i] = __v"
                     , rawGo "__v++"
                     ]
                 ] <> accInit32 <>
                 [ rawGo "__pos := 0"
                 , GoForRange "__pos < len(__buf32)"
                     ([ rawGo "__curVal := int64(__buf32[__pos])"
                      , rawGo "_ = __curVal"
                      ] <> letStmts
                        <> hoistStmts
                        <> accStep32
                        <> [ rawGo "__pos++"
                           , rawGo "__rest := __buf32[__pos:]"
                           , rawGo "__write := 0"
                           , GoForRange "_, __v32 := range __rest"
                               [ rawGo "__x := int64(__v32)"
                               , rawGo "_ = __x"
                               , GoIfElse pred32
                                   [ rawGo "__rest[__write] = __v32"
                                   , rawGo "__write++"
                                   ]
                                   []
                               ]
                           , rawGo "__buf32 = __buf32[:__pos+__write]"
                           ])
                 , accRet32
                 ])
                []
            , rawGo "__buf := make([]int64, 0, 64)"
            , GoForRange "__curr := __upper; !(__curr < __lower); __curr = gopurs_runtime.IntSub(__curr, int64(1))"
                [ rawGo "__buf = append(__buf, __curr)" ]
            , GoForRange "__l, __r := 0, len(__buf)-1; __l < __r; __l, __r = __l+1, __r-1"
                [ rawGo "__buf[__l], __buf[__r] = __buf[__r], __buf[__l]" ]
            , rawGo "__acc := __seed"
            , rawGo "__pos := 0"
            , GoForRange "__pos < len(__buf)"
                ([ rawGo "__curVal := __buf[__pos]"
                 , rawGo "_ = __curVal"
                 ] <> letStmts
                   <> accStep64
                   <> [ rawGo "__pos++"
                      , rawGo "__rest := __buf[__pos:]"
                      , rawGo "__write := 0"
                      , GoForRange "_, __x := range __rest"
                          [ rawGo "_ = __x"
                          , GoIfElse predGo
                              [ rawGo "__rest[__write] = __x"
                              , rawGo "__write++"
                              ]
                              []
                          ]
                      , rawGo "__buf = __buf[:__pos+__write]"
                      ])
            , GoReturn (GoVar "__acc")
            ])
      TailFilterSelf condGo, _ ->
        let
          directAccStep32 =
            if fw.isAddFold then
              [ GoAssign "__elem" c.headExpr
              , rawGo "__acc32 += int32(__elem)"
              ]
            else
              accStep64
        in
          GoBlock
            [ GoIfElse (rawGo "__upper < __lower")
                [ GoReturn (GoVar "__seed") ]
                []
            , GoIfElse (rawGo "__lower > -2147483648 && __upper <= 2147483647 && __seed == int64(int32(__seed))")
                (accInit32 <>
                 [ GoForRange "__curVal := __lower; __curVal <= __upper; __curVal++"
                     ([ rawGo "_ = __curVal" ] <> letStmts <>
                      [ GoIfElse condGo directAccStep32 [] ])
                 , accRet32
                 ])
                []
            , rawGo "__buf := make([]int64, 0, 64)"
            , GoForRange "__curr := __upper; !(__curr < __lower); __curr = gopurs_runtime.IntSub(__curr, int64(1))"
                [ rawGo "__buf = append(__buf, __curr)" ]
            , GoForRange "__l, __r := 0, len(__buf)-1; __l < __r; __l, __r = __l+1, __r-1"
                [ rawGo "__buf[__l], __buf[__r] = __buf[__r], __buf[__l]" ]
            , rawGo "__acc := __seed"
            , GoForRange "_, __curVal := range __buf"
                ([ rawGo "_ = __curVal" ] <> letStmts <>
                 [ GoIfElse condGo accStep64 [] ])
            , GoReturn (GoVar "__acc")
            ]
      _, _ ->
        let
          directAccStep32 =
            if fw.isAddFold then
              [ GoAssign "__elem" c.headExpr
              , rawGo "__acc32 += int32(__elem)"
              ]
            else
              accStep64
        in
          GoBlock
            [ GoIfElse (rawGo "__upper < __lower")
                [ GoReturn (GoVar "__seed") ]
                []
            , GoIfElse (rawGo "__lower > -2147483648 && __upper <= 2147483647")
                (accInit32 <>
                 [ GoForRange "__curVal := __lower; __curVal <= __upper; __curVal++"
                     ([ rawGo "_ = __curVal" ] <> letStmts <> directAccStep32)
                 , accRet32
                 ])
                []
            , rawGo "__buf := make([]int64, 0, 64)"
            , GoForRange "__curr := __upper; !(__curr < __lower); __curr = gopurs_runtime.IntSub(__curr, int64(1))"
                [ rawGo "__buf = append(__buf, __curr)" ]
            , GoForRange "__l, __r := 0, len(__buf)-1; __l < __r; __l, __r = __l+1, __r-1"
                [ rawGo "__buf[__l], __buf[__r] = __buf[__r], __buf[__l]" ]
            , rawGo "__acc := __seed"
            , GoForRange "_, __curVal := range __buf"
                ([ rawGo "_ = __curVal" ] <> letStmts <> accStep64)
            , GoReturn (GoVar "__acc")
            ]
  in
    GoFunctionDecl
      { name: generated unit fw.native
      , params: [ Tuple "__lower" TypeInt64, Tuple "__upper" TypeInt64, Tuple "__seed" TypeInt64 ]
      , result: TypeInt64
      , body
      }
