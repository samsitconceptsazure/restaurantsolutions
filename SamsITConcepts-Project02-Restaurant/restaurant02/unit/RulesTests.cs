using Xunit;
public class RulesTests{[Theory][InlineData("New","Preparing",true)][InlineData("Preparing","Ready",true)][InlineData("Ready","Served",true)][InlineData("New","Served",false)][InlineData("Ready","New",false)]public void Transition(string a,string b,bool expected)=>Assert.Equal(expected,Rules.Valid(a,b));}
